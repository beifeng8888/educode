# backend for educode

### config

config file is manifest/config/config.yaml
```yaml
# https://goframe.org/docs/web/server-config-file-template
server:
  address:     ":8000"
  # start api doc
  # openapiPath: "/api.json"
  # swaggerPath: "/swagger"

# Namespace for kubernetes
namespace: "educode"

# Percentage of request resources
requestPercent: 0.1

# CROS
cros:
  allowDomain:
  - localhost

# https://goframe.org/docs/core/glog-config
logger:
  level : "ERRO"
  stdout: true

# https://goframe.org/docs/core/gdb-config-file
database:
  default:
    # change mysql url to your own
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"


redis:
  # change address and pass to your own
  redis:
  default:
    address: 127.0.0.1:6379
  proxyAuth:
    address: 127.0.0.1:6379
    # pass: 114514
```

### how to use

change mysql url to your own and run.
```sh
migrate -database "mysql://root:12345678@tcp(localhost:3306)/test" -path db/migrations up
go run main.go
```

