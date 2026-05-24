module github.com/philiaspace/phi-test

go 1.22

require (
	github.com/lib/pq v1.10.9
	github.com/philiaspace/phi-core v0.0.0
	github.com/philiaspace/phi-middleware v0.0.0
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/philiaspace/phi-utils v0.0.0 // indirect
)

replace (
	github.com/philiaspace/phi-core => ../phi-core
	github.com/philiaspace/phi-middleware => ../phi-middleware
	github.com/philiaspace/phi-utils => ../phi-utils
)
