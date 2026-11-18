.DEFAULT_GOAL := list

BASE_URL ?= http://127.0.0.1:8080
CURL := curl -w '\nstatus: %{http_code}\n'
ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
empty :=
space := $(empty) $(empty)
comma := ,

# 把这些目标声明为伪目标，告诉 make：它们是要执行的命令，不代表需要生成的同名文件，每次调用都应执行。
.PHONY: list user create update delete transfer acc-list account acc-batch prod-create prod-update

list:
	$(CURL) $(BASE_URL)/users

user:
	$(CURL) $(BASE_URL)/users/$(word 1,$(ARGS))

create:
	$(CURL) -X POST $(BASE_URL)/users \
		-H 'Content-Type: application/json' \
		-d '{"name":"$(word 1,$(ARGS))","email":"$(word 2,$(ARGS))"}'

update:
	$(CURL) -X PUT $(BASE_URL)/users/$(word 1,$(ARGS)) \
		-H 'Content-Type: application/json' \
		-d '{"name":"$(word 2,$(ARGS))","email":"$(word 3,$(ARGS))"}'

delete:
	$(CURL) -X DELETE $(BASE_URL)/users/$(word 1,$(ARGS))

transfer:
	$(CURL) -X POST $(BASE_URL)/transfer \
		-H 'Content-Type: application/json' \
		-d '{"from_id":$(word 1,$(ARGS)),"to_id":$(word 2,$(ARGS)),"cents":$(word 3,$(ARGS))}'

acc-list:
	$(CURL) $(BASE_URL)/accounts

account:
	$(CURL) $(BASE_URL)/accounts/$(word 1,$(ARGS))

acc-batch:
	$(CURL) '$(BASE_URL)/accounts/batch?ids=$(subst $(space),$(comma),$(strip $(ARGS)))'

acc-save:
	$(CURL) -X PUT $(BASE_URL)/accounts/save \
		-H 'Content-Type: application/json' \
		-d '{"id":$(word 1,$(ARGS)),"cents":$(word 2,$(ARGS))}'

acc-draw:
	$(CURL) -X PUT $(BASE_URL)/accounts/draw \
		-H 'Content-Type: application/json' \
		-d '{"id":$(word 1,$(ARGS)),"cents":$(word 2,$(ARGS))}'


prod-list:
	$(CURL) $(BASE_URL)/products

product:
	$(CURL) $(BASE_URL)/products/$(word 1,$(ARGS))

prod-create:
	$(CURL) -X POST $(BASE_URL)/products \
		-H 'Content-Type: application/json' \
		-d '{"sku":"$(sku)","name":"$(name)","status":$(or $(status),0),"category_id":$(or $(category_id),0),"price_cents":$(or $(price_cents),0),"stock":$(or $(stock),0)}'

prod-update:
	$(CURL) -X PUT $(BASE_URL)/products/$(id) \
		-H 'Content-Type: application/json' \
		-d '{"sku":"$(sku)","name":"$(name)","status":$(or $(status),0),"category_id":$(or $(category_id),0),"price_cents":$(or $(price_cents),0),"stock":$(or $(stock),0)}'

prod-delete:
	$(CURL) -X DELETE $(BASE_URL)/products/$(word 1,$(ARGS))

prod-batch:
	$(CURL) -X POST $(BASE_URL)/products/batch

# Treat positional arguments as no-op targets after the requested command.
ifneq ($(strip $(ARGS)),)
$(ARGS):
	@:
endif
