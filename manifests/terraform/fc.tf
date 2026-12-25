# 持久化：QTFOUNDER_STORE=oss 时家庭与天气快照落对象存储（families.json / weather.json）；
#   数据桶（QTFOUNDER_OSS_BUCKET）私有，FC 容器可读写、容器回收数据仍在。
#   凭据：provider 通过环境变量读静态 AK/SK（QTFOUNDER_OSS_*，照 qtcloud-course 惯例）；
#   此 AK/SK 会明文落入 tfstate，生产环境建议后续改用 FC 密钥管理/配置中心注入。
resource "alicloud_oss_bucket" "data" {
  bucket = var.oss_data_bucket

  tags = {
    App         = "qtfounder-data"
    Environment = var.environment
  }
}

# 函数计算（FC 3.0）：custom.debian12 runtime + ZIP 代码包。
# 参考 qtcloud-asset-provider 模式（无 Docker/镜像仓库依赖）：
#   - Go 静态编译为 bootstrap 打 ZIP 上传 OSS（不再带数据快照：创作数据接口已下线）
#   - custom runtime 经 custom_runtime_config 指定启动命令与监听端口（9000）与健康检查（/healthz）
#   - HTTP 触发器公开访问（authType=anonymous）：身份判定全在应用层回查身份云，
#     触发器侧不做 JWT 验签——旧的自签 RS256 双层校验随账号体系接入 qtcloud-auth 退役
resource "alicloud_fcv3_function" "this" {
  function_name        = "${var.project}-${var.environment}"
  description          = "qtfounder 账号服务（回查身份云 qtcloud-auth）"
  runtime              = "custom.debian12"
  handler              = "not-used"
  memory_size          = var.fc_memory
  cpu                  = 0.5
  disk_size            = 512
  timeout              = var.fc_timeout
  instance_concurrency = 10
  internet_access      = true

  code {
    oss_bucket_name = var.code_bucket
    oss_object_name = var.code_object
  }

  custom_runtime_config {
    command = ["./bootstrap"]
    port    = 9000

    # 健康检查探 /healthz；不显式声明会漂移回默认的 /health
    health_check_config {
      http_get_url          = "/healthz"
      initial_delay_seconds = 1
      period_seconds        = 10
      timeout_seconds       = 3
      success_threshold     = 1
      failure_threshold     = 3
    }
  }

  # 访问控制：本服务不签令牌、不存密钥，只把 Authorization 头回查身份云
  # （<QTFOUNDER_API_BASE_URL>/qtcloud-auth/userinfo）。上游是唯一身份来源。
  environment_variables = {
    QTFOUNDER_ADDR                  = ":9000"
    QTFOUNDER_API_BASE_URL          = var.api_base_url
    QTFOUNDER_STORE                 = "oss"
    QTFOUNDER_OSS_BUCKET            = alicloud_oss_bucket.data.bucket
    QTFOUNDER_OSS_ENDPOINT          = var.oss_endpoint
    QTFOUNDER_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTFOUNDER_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
    QTFOUNDER_WEATHER_LOCATION      = "滁州"
    QTFOUNDER_WEATHER_LAT           = "32.3219"
    QTFOUNDER_WEATHER_LON           = "118.2978"
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# HTTP 触发器：公开访问（authType=anonymous），鉴权交给应用层回查身份云。
# 旧的自签 JWT 配置（jwks.json / jwt_public_key.pem / whitelist）随账号体系迁走一并删除：
# 留着 jwt 验签会把身份云签的令牌当陌生凭据拦在边缘。
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    # 家庭记忆接口有写操作：只给 GET 会把 POST/PUT/DELETE 拒在边缘（表现为 404/405，不像鉴权问题）
    methods = ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
  })
}

# 定时触发器：每小时投递一次事件（payload=weather-refresh）；
# weather.Service 按天缓存，同一天只真正请求一次上游，每小时触发兼作跨日与失败重试。
resource "alicloud_fcv3_trigger" "timer" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "weather-daily"
  trigger_type  = "timer"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    cronExpression = "@every 1h"
    enable         = true
    payload        = "weather-refresh"
  })
}
