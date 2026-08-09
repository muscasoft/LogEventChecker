module usagesbasic

go 1.22

require (
	fakelog v0.0.0
	go.uber.org/zap v0.0.0
)

replace fakelog => ../../fakelog

replace go.uber.org/zap => ../../fakezap
