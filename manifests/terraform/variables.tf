variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtfounder"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "api_base_url" {
  description = "API 网关基址，身份云从它派生（<<base>>/qtcloud-auth）"
  type        = string
  default     = "https://api.quanttide.com"
}

variable "code_bucket" {
  description = "ZIP 代码包所在 OSS 桶（FC custom runtime）"
  type        = string
  default     = "qtcloud-asset"
}

variable "code_object" {
  description = "ZIP 代码包在桶内的对象路径。CI 传带 git sha 的路径（deploy-provider.yml 的 OSS_CODE_OBJECT）——同名对象重复上传时 FC 不会重新拉取代码；本地 apply 需自行传新路径"
  type        = string
  default     = "qtfounder/provider/qtfounder-provider-go-linux-amd64.zip"
}

variable "oss_data_bucket" {
  description = "provider 运行时数据 OSS 桶（私有，QTFOUNDER_OSS_BUCKET；families.json / weather.json 两个快照对象）"
  type        = string
  default     = "qtfounder-provider"
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（provider 运行时 QTFOUNDER_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 运行时访问 OSS 的 AccessKey ID（FC 环境变量 QTFOUNDER_OSS_ACCESS_KEY_ID；会明文落入 tfstate，生产建议后续改用 FC 密钥管理注入）"
  type        = string
  sensitive   = true
}

variable "oss_access_key_secret" {
  description = "provider 运行时访问 OSS 的 AccessKey Secret（FC 环境变量 QTFOUNDER_OSS_ACCESS_KEY_SECRET；会明文落入 tfstate）"
  type        = string
  sensitive   = true
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}
