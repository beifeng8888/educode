# backend for educode

### config

config file is manifest/config/config.yaml

### how to use

change mysql url to your own and run.
```sh
migrate -database "mysql://root:12345678@tcp(localhost:3306)/test" -path /root/educode/db/migrations up
go run main.go
```

