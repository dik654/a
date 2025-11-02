package errs

import "fmt"

func Wrap(reason error, err error) error {
	return fmt.Errorf("%w: %v", reason, err)
}
