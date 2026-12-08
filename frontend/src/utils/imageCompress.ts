const ALLOWED_AVATAR_MIME_TYPES = new Set(['image/png', 'image/jpeg', 'image/webp'])

const EXT_TO_MIME: Record<string, string> = {
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
}

const MIME_TO_EXT: Record<string, string> = {
  'image/webp': '.webp',
  'image/jpeg': '.jpg',
  'image/png': '.png',
}

export interface AvatarCropRect {
  sx: number
  sy: number
  size: number
}

export interface AvatarCompressOptions {
  maxSourceBytes?: number
  maxDimension?: number
  targetMaxBytes?: number
  hardMaxBytes?: number
  skipThresholdBytes?: number
  crop?: AvatarCropRect
}

export interface AvatarCompressResult {
  file: File
  originalSize: number
  compressedSize: number
  wasCompressed: boolean
  width: number
  height: number
}

interface DecodedImage {
  width: number
  height: number
  drawSquareCrop: (ctx: CanvasRenderingContext2D, sx: number, sy: number, sSize: number, dSize: number) => void
  release: () => void
}

function getFileExt(name: string): string {
  const idx = name.lastIndexOf('.')
  return idx >= 0 ? name.slice(idx).toLowerCase() : ''
}

function replaceFileExt(name: string, nextExt: string): string {
  const trimmed = name.trim() || 'avatar'
  const idx = trimmed.lastIndexOf('.')
  const base = idx > 0 ? trimmed.slice(0, idx) : trimmed
  return `${base}${nextExt}`
}

export function resolveAvatarSourceMime(file: File): string {
  if (ALLOWED_AVATAR_MIME_TYPES.has(file.type)) {
    return file.type
  }
  const ext = getFileExt(file.name)
  return EXT_TO_MIME[ext] ?? ''
}

async function decodeImage(file: File): Promise<DecodedImage> {
  if (typeof createImageBitmap === 'function') {
    try {
      const bitmap = await createImageBitmap(file)
      return {
        width: bitmap.width,
        height: bitmap.height,
        drawSquareCrop(ctx, sx, sy, sSize, dSize) {
          ctx.drawImage(bitmap, sx, sy, sSize, sSize, 0, 0, dSize, dSize)
        },
        release() {
          bitmap.close()
        },
      }
    } catch {
      // Fall back to HTMLImageElement if createImageBitmap fails for this source
    }
  }

  const url = URL.createObjectURL(file)
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('无法解析所选图片，请更换图片重试'))
      el.src = url
    })
    return {
      width: img.naturalWidth,
      height: img.naturalHeight,
      drawSquareCrop(ctx, sx, sy, sSize, dSize) {
        ctx.drawImage(img, sx, sy, sSize, sSize, 0, 0, dSize, dSize)
      },
      release() {
        URL.revokeObjectURL(url)
      },
    }
  } catch (err) {
    URL.revokeObjectURL(url)
    throw err
  }
}

function canvasToBlob(canvas: HTMLCanvasElement, type: string, quality?: number): Promise<Blob | null> {
  return new Promise((resolve) => {
    canvas.toBlob((blob) => resolve(blob), type, quality)
  })
}

async function encodeCanvas(
  decoded: DecodedImage,
  sx: number,
  sy: number,
  cropSize: number,
  targetDim: number,
  targetMaxBytes: number,
  sourceMime: string,
): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = targetDim
  canvas.height = targetDim
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('当前浏览器不支持图片压缩处理')
  }

  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  decoded.drawSquareCrop(ctx, sx, sy, cropSize, targetDim)

  // 1) Prefer WebP (preserves transparency + optimal compression ratio)
  const webpQualities = [0.86, 0.76, 0.65, 0.52]
  let bestWebp: Blob | null = null
  for (const q of webpQualities) {
    const blob = await canvasToBlob(canvas, 'image/webp', q)
    if (!blob || blob.type !== 'image/webp') {
      bestWebp = null
      break
    }
    bestWebp = blob
    if (blob.size <= targetMaxBytes) {
      return blob
    }
  }
  if (bestWebp) {
    return bestWebp
  }

  // 2) Fallback when WebP encoding isn't supported: try PNG for transparent sources if compact
  if (sourceMime === 'image/png') {
    const pngBlob = await canvasToBlob(canvas, 'image/png')
    if (pngBlob && pngBlob.size <= targetMaxBytes) {
      return pngBlob
    }
  }

  // 3) JPEG fallback on opaque background
  ctx.globalCompositeOperation = 'destination-over'
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, targetDim, targetDim)
  ctx.globalCompositeOperation = 'source-over'

  const jpegQualities = [0.86, 0.76, 0.65, 0.52]
  let bestJpeg: Blob | null = null
  for (const q of jpegQualities) {
    const blob = await canvasToBlob(canvas, 'image/jpeg', q)
    if (!blob) continue
    bestJpeg = blob
    if (blob.size <= targetMaxBytes) {
      return blob
    }
  }
  if (bestJpeg) {
    return bestJpeg
  }

  throw new Error('头像图片编码失败，请尝试其他图片')
}

export function validateAvatarSourceFile(
  file: File,
  maxSourceBytes = 20 * 1024 * 1024,
): string {
  const sourceMime = resolveAvatarSourceMime(file)
  if (!sourceMime) {
    throw new Error('仅支持 PNG、JPG 或 WebP 格式图片')
  }
  if (file.size <= 0 || file.size > maxSourceBytes) {
    throw new Error('原图大小需在 20MB 以内')
  }
  return sourceMime
}

/**
 * 在浏览器端对头像进行 1:1 裁剪与自适应压缩（优先 WebP），
 * 减少传输体积和存储占用；若原图未做局部裁剪且已足够小则保留原文件避免二次压缩损画质。
 */
export async function compressAvatarImage(
  file: File,
  options: AvatarCompressOptions = {},
): Promise<AvatarCompressResult> {
  const maxSourceBytes = options.maxSourceBytes ?? 20 * 1024 * 1024
  const maxDimension = options.maxDimension ?? 512
  const targetMaxBytes = options.targetMaxBytes ?? 300 * 1024
  const hardMaxBytes = options.hardMaxBytes ?? 5 * 1024 * 1024
  const skipThresholdBytes = options.skipThresholdBytes ?? 80 * 1024

  const sourceMime = validateAvatarSourceFile(file, maxSourceBytes)

  const decoded = await decodeImage(file)
  try {
    const { width, height } = decoded
    if (width <= 0 || height <= 0) {
      throw new Error('无法读取图片尺寸，请更换图片')
    }

    let cropSize = Math.min(width, height)
    let sx = Math.floor((width - cropSize) / 2)
    let sy = Math.floor((height - cropSize) / 2)
    if (options.crop) {
      cropSize = Math.max(1, Math.min(width, height, Math.round(options.crop.size)))
      sx = Math.max(0, Math.min(width - cropSize, Math.round(options.crop.sx)))
      sy = Math.max(0, Math.min(height - cropSize, Math.round(options.crop.sy)))
    }
    const isFullSquare = sx === 0 && sy === 0 && cropSize === width && cropSize === height
    const initialDim = Math.min(cropSize, maxDimension)

    // Keep already-compact, appropriately sized square images untouched when no custom sub-crop was chosen
    if (isFullSquare && width <= maxDimension && height <= maxDimension && file.size <= skipThresholdBytes) {
      const normalizedFile = file.type
        ? file
        : new File([file], replaceFileExt(file.name, MIME_TO_EXT[sourceMime] ?? '.png'), {
            type: sourceMime,
            lastModified: file.lastModified,
          })
      return {
        file: normalizedFile,
        originalSize: file.size,
        compressedSize: normalizedFile.size,
        wasCompressed: false,
        width,
        height,
      }
    }

    const dimSteps = [initialDim, Math.min(initialDim, 384), Math.min(initialDim, 256)].filter(
      (v, i, arr) => v > 0 && arr.indexOf(v) === i,
    )

    let outBlob: Blob | null = null
    let finalDim = initialDim
    for (const dim of dimSteps) {
      finalDim = dim
      outBlob = await encodeCanvas(decoded, sx, sy, cropSize, dim, targetMaxBytes, sourceMime)
      if (outBlob.size <= targetMaxBytes) {
        break
      }
    }

    if (!outBlob) {
      throw new Error('头像压缩失败，请重试')
    }

    // If re-encoding didn't shrink an already-small uncropped <=512px square image, keep the smaller original
    if (
      isFullSquare &&
      outBlob.size >= file.size &&
      width <= maxDimension &&
      height <= maxDimension &&
      file.size <= hardMaxBytes
    ) {
      const normalizedFile = file.type
        ? file
        : new File([file], replaceFileExt(file.name, MIME_TO_EXT[sourceMime] ?? '.png'), {
            type: sourceMime,
            lastModified: file.lastModified,
          })
      return {
        file: normalizedFile,
        originalSize: file.size,
        compressedSize: normalizedFile.size,
        wasCompressed: false,
        width,
        height,
      }
    }

    if (outBlob.size > hardMaxBytes) {
      throw new Error('压缩后头像仍超过 5MB 限制，请更换图片')
    }

    const outExt = MIME_TO_EXT[outBlob.type] ?? '.webp'
    const compressedFile = new File([outBlob], replaceFileExt(file.name, outExt), {
      type: outBlob.type || 'image/webp',
      lastModified: Date.now(),
    })

    return {
      file: compressedFile,
      originalSize: file.size,
      compressedSize: compressedFile.size,
      wasCompressed: compressedFile.size < file.size,
      width: finalDim,
      height: finalDim,
    }
  } finally {
    decoded.release()
  }
}
