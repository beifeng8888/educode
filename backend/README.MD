# backend for educode

### config

config file is manifest/config/config.yaml
```yaml
# CORS
cros:
  allowDomain:
  - localhost
  - *

kubernetes:
  # use kubeconfig or in-cluster config
  # kubeconfig: /home/user/.kube/config
  namespace: educode-space


# https://goframe.org/docs/web/server-config-file-template
server:
  address:     ":8000"
  # start api doc
  # openapiPath: "/api.json"
  # swaggerPath: "/swagger"

# https://goframe.org/docs/core/glog-config
logger:
  level : "WARN"
  stdout: true

# https://goframe.org/docs/core/gdb-config-file
database:
  default:
    # change mysql url to your own
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
    # debug: true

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

