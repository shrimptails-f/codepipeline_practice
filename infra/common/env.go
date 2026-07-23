package common

type Environment string

const (
	EnvironmentDev Environment = "dev"
	EnvironmentStg Environment = "stg"
)

func (e Environment) String() string {
	return string(e)
}
