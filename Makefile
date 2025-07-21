ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "educode"
DOCKER_NAME = "educode"

include ./hack/hack-cli.mk
include ./hack/hack.mk