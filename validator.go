package validate

type Validator interface {
	Validate(any) error
}
