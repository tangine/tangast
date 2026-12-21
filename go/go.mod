module github.com/tangine/tangast/go

go 1.27.5

require (
	github.com/tangine/tangine/go v1.0.1-0.20261221173640-b81eca9f2422
	gopkg.in/yaml.v3 v3.0.1
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

replace github.com/tangine/tangine/go => ../../tangine/go
