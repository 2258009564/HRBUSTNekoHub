export interface LegalSection {
  title: string
  items: string[]
}

export interface OpenSourceLicenseItem {
  id: string
  name: string
  category: 'project' | 'frontend' | 'backend'
  license: string
  copyright: string
  description: string
  repoUrl: string
  licenseText: string
}

export const PRIVACY_POLICY_VERSION = '1.0.0'
export const PRIVACY_POLICY_UPDATED_AT = '2026-12-08'
export const GITHUB_REPO_URL = 'https://github.com/Glassous/HRBUSTNekoHub'
export const GITHUB_ISSUES_URL = 'https://github.com/Glassous/HRBUSTNekoHub/issues'
export const GITHUB_ISSUES_API_URL = 'https://api.github.com/repos/Glassous/HRBUSTNekoHub/issues?state=open&per_page=10'

export const PRIVACY_POLICY_SECTIONS: LegalSection[] = [
  {
    title: '1. 我们收集的信息',
    items: [
      '账号基础信息：注册与登录所需的邮箱地址、加密存储的密码哈希、用户昵称、所属学院/专业及年级。',
      '校园身份认证信息：仅用于核验本校学生身份。学号信息在服务端采用加盐 SHA-256 单向哈希保存，不保存明文学号；校园邮箱验证码仅用于一次性核验。',
      '用户产生的内容：你主动上传的学习资料文件、课程关联信息、发表的评论/回复、点赞、收藏、学习合集及举报申诉记录。',
      '头像与本地偏好：你主动上传的头像图片（存储于对象存储），以及浏览器本地保存的登录令牌与浅色/深色主题偏好。',
    ],
  },
  {
    title: '2. 信息的使用与存储',
    items: [
      '所收集信息仅用于提供资料检索、在线预览、签名下载、校园身份核验、社区互动及违规内容治理等核心功能。',
      '文件下载与在线预览均通过短期有效的签名链接直连对象存储，不公开暴露永久直链。',
      '我们不会向任何无关第三方出售、出租或共享你的个人邮箱或身份信息。',
    ],
  },
  {
    title: '3. 你的权利与协议更新',
    items: [
      '你可以在「设置」中随时查看并修改昵称、头像、学院专业与年级，或删除自己上传的资料与发布的评论。',
      '当本隐私协议发生实质性更新时，我们将提升协议版本号并在你登录后弹窗提示重新确认；如不同意更新后的协议，你可以选择退出登录并停止使用本平台服务。',
      '如需进一步的数据删除协助或隐私咨询，可通过 GitHub 仓库 Issue 联系项目维护者。',
    ],
  },
]

export const TERMS_OF_SERVICE_SECTIONS: LegalSection[] = [
  {
    title: '1. 社区规范与学术诚信',
    items: [
      '本平台仅用于哈尔滨理工大学同学间合法、友善的学习资料交流与课程经验分享。',
      '严禁上传涉密考试试卷、未经授权的商业付费课程/出版物、恶意软件、广告引流及违法违规或人身攻击内容。',
      '请勿利用平台资料从事违背学术诚信的行为，共同维护健康的校园学习社区环境。',
    ],
  },
  {
    title: '2. 版权与免责声明',
    items: [
      '平台内的学习资料均由用户自主上传分享，其版权归原作者、授课教师或相关权利人所有，平台不主张对用户上传资料的原始著作权。',
      '若你认为某份资料侵犯了你的合法权益，可使用页面内的「举报」功能或通过 GitHub Issue 联系维护者，核实后将及时下架处理。',
    ],
  },
]

const MIT_LICENSE_TEMPLATE = (yearHolder: string) => `MIT License

Copyright (c) ${yearHolder}

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.`

const APACHE_2_SUMMARY = `Apache License, Version 2.0 (摘要)

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at:

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.`

export const PROJECT_LICENSE: OpenSourceLicenseItem = {
  id: 'hrbust-nekohub',
  name: '理工猫咖 · HRBUSTNekoHub（本项目）',
  category: 'project',
  license: 'MIT',
  copyright: '2026 Glassous',
  description: '哈尔滨理工大学开源学习资料共享平台（前端、管理端与后端服务）',
  repoUrl: GITHUB_REPO_URL,
  licenseText: MIT_LICENSE_TEMPLATE('2026 Glassous'),
}

export const THIRD_PARTY_LICENSES: OpenSourceLicenseItem[] = [
  {
    id: 'vue',
    name: 'Vue 3',
    category: 'frontend',
    license: 'MIT',
    copyright: '2018-present Yuxi (Evan) You & Vue Contributors',
    description: '渐进式 JavaScript 用户界面框架',
    repoUrl: 'https://github.com/vuejs/core',
    licenseText: MIT_LICENSE_TEMPLATE('2018-present, Yuxi (Evan) You'),
  },
  {
    id: 'vue-router',
    name: 'Vue Router',
    category: 'frontend',
    license: 'MIT',
    copyright: '2013-present Eduardo San Martin Morote',
    description: 'Vue.js 官方路由管理器',
    repoUrl: 'https://github.com/vuejs/router',
    licenseText: MIT_LICENSE_TEMPLATE('2013-present Eduardo San Martin Morote'),
  },
  {
    id: 'pinia',
    name: 'Pinia',
    category: 'frontend',
    license: 'MIT',
    copyright: '2019-present Eduardo San Martin Morote',
    description: '直观、类型安全的 Vue 状态管理库',
    repoUrl: 'https://github.com/vuejs/pinia',
    licenseText: MIT_LICENSE_TEMPLATE('2019-present Eduardo San Martin Morote'),
  },
  {
    id: 'tailwindcss',
    name: 'Tailwind CSS',
    category: 'frontend',
    license: 'MIT',
    copyright: 'Tailwind Labs, Inc.',
    description: '原子化 CSS 框架，驱动 M3E 设计令牌与响应式布局',
    repoUrl: 'https://github.com/tailwindlabs/tailwindcss',
    licenseText: MIT_LICENSE_TEMPLATE('Tailwind Labs, Inc.'),
  },
  {
    id: 'material-color-utilities',
    name: '@material/material-color-utilities',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'Google LLC',
    description: 'Material Design 3 动态色彩与 HCT 调色板算法库',
    repoUrl: 'https://github.com/material-foundation/material-color-utilities',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'material-symbols',
    name: 'Material Design Icons (SVG)',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'Google LLC',
    description: 'Material Design 图标与符号集（内置 SVG 矢量路径）',
    repoUrl: 'https://github.com/google/material-design-icons',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'vite',
    name: 'Vite',
    category: 'frontend',
    license: 'MIT',
    copyright: '2019-present VoidZero Inc. & Vite Contributors',
    description: '下一代前端开发与构建工具',
    repoUrl: 'https://github.com/vitejs/vite',
    licenseText: MIT_LICENSE_TEMPLATE('2019-present VoidZero Inc. and Vite contributors'),
  },
  {
    id: 'docx-preview',
    name: 'docx-preview',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'Volodymyr Baydalka',
    description: '纯浏览器端 Word (.docx) 文档保真渲染引擎',
    repoUrl: 'https://github.com/VolodymyrBaydalka/docxjs',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'xlsx',
    name: 'SheetJS (xlsx)',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'SheetJS LLC',
    description: '纯浏览器端 Excel (.xls / .xlsx) 电子表格解析库',
    repoUrl: 'https://git.sheetjs.com/sheetjs/sheetjs',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'pptx-preview',
    name: 'pptx-preview',
    category: 'frontend',
    license: 'ISC',
    copyright: 'pptx-preview Contributors',
    description: '纯前端 PowerPoint (.pptx) 幻灯片在线渲染组件',
    repoUrl: 'https://github.com/niceriver/pptx-preview',
    licenseText: MIT_LICENSE_TEMPLATE('pptx-preview Contributors'),
  },
  {
    id: 'cfb',
    name: 'SheetJS CFB',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'SheetJS LLC',
    description: 'OLE2 复合二进制文档 (.doc / .ppt) 解析支持库',
    repoUrl: 'https://git.sheetjs.com/sheetjs/sheetjs',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'pdfjs-dist',
    name: 'PDF.js (pdfjs-dist)',
    category: 'frontend',
    license: 'Apache-2.0',
    copyright: 'Mozilla and individual contributors',
    description: 'Mozilla 开源纯前端 PDF 解析与 Canvas 渲染引擎',
    repoUrl: 'https://github.com/mozilla/pdf.js',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'gin',
    name: 'Gin Web Framework',
    category: 'backend',
    license: 'MIT',
    copyright: '2014 Manuel Martínez-Almeida',
    description: '高性能 Go HTTP Web 框架',
    repoUrl: 'https://github.com/gin-gonic/gin',
    licenseText: MIT_LICENSE_TEMPLATE('2014 Manuel Martínez-Almeida'),
  },
  {
    id: 'gorm',
    name: 'GORM',
    category: 'backend',
    license: 'MIT',
    copyright: '2013-present Jinzhu',
    description: 'Go 语言全功能 ORM 库',
    repoUrl: 'https://github.com/go-gorm/gorm',
    licenseText: MIT_LICENSE_TEMPLATE('2013-present Jinzhu <wosmvp@gmail.com>'),
  },
  {
    id: 'aws-sdk-go-v2',
    name: 'AWS SDK for Go v2 (S3)',
    category: 'backend',
    license: 'Apache-2.0',
    copyright: 'Amazon.com, Inc. or its affiliates',
    description: 'S3 兼容对象存储与预签名直链客户端',
    repoUrl: 'https://github.com/aws/aws-sdk-go-v2',
    licenseText: APACHE_2_SUMMARY,
  },
  {
    id: 'golang-jwt',
    name: 'golang-jwt/jwt',
    category: 'backend',
    license: 'MIT',
    copyright: '2012 Dave Grijalva & golang-jwt Contributors',
    description: 'Go 语言 JSON Web Token 签发与校验库',
    repoUrl: 'https://github.com/golang-jwt/jwt',
    licenseText: MIT_LICENSE_TEMPLATE('2012 Dave Grijalva, 2021 golang-jwt maintainers'),
  },
  {
    id: 'glebarez-sqlite',
    name: 'glebarez/sqlite',
    category: 'backend',
    license: 'MIT',
    copyright: '2021-present glebarez',
    description: '纯 Go 实现的 SQLite GORM 驱动',
    repoUrl: 'https://github.com/glebarez/sqlite',
    licenseText: MIT_LICENSE_TEMPLATE('2021 glebarez'),
  },
]
