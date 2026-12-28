package fixtures

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func someFunc() error                    { return nil }
func multiReturn() (int, error)          { return 0, nil }
func tripleReturn() (int, string, error) { return 0, "", nil }
func xFunc(_ context.Context) error      { return nil }
func compute() int                       { return 0 }
func httpServer() *http.Server           { return &http.Server{} }
func newCtx() context.Context            { return context.Background() }
func errorsJoin(errs ...error) error     { return errors.Join(errs...) }
func wrap(s string, e error) error       { return fmt.Errorf(s+": %w", e) }

func bugSimple(err error) error {
	// ruleid: shadowed-err-check
	if xErr := xFunc(newCtx()); err != nil {
		return wrap("x", xErr)
	}
	return nil
}

func bugListenAndServe() (err error) {
	srv := httpServer()
	// ruleid: shadowed-err-check
	if svrErr := srv.ListenAndServe(); err != nil {
		err = errorsJoin(err, wrap("listen", svrErr))
	}
	return
}

func bugMultiAssign() (err error) {
	// ruleid: shadowed-err-check
	if v, xErr := multiReturn(); err != nil {
		_ = v
		err = errorsJoin(err, xErr)
	}
	return
}

func bugTripleAssign() (err error) {
	// ruleid: shadowed-err-check
	if a, b, innerErr := tripleReturn(); err != nil {
		_ = a
		_ = b
		err = errorsJoin(err, innerErr)
	}
	return
}

func bugEqualsNil() (err error) {
	// ruleid: shadowed-err-check
	if xErr := someFunc(); err == nil {
		_ = xErr
	}
	return
}

func okSimple() error {
	// ok: shadowed-err-check
	if err := someFunc(); err != nil {
		return err
	}
	return nil
}

func okSimpleEqualsNil() {
	// ok: shadowed-err-check
	if err := someFunc(); err == nil {
		fmt.Println("success")
	}
}

func okMultiAssign() error {
	// ok: shadowed-err-check
	if v, err := multiReturn(); err != nil {
		_ = v
		return err
	}
	return nil
}

func okTripleAssign() error {
	// ok: shadowed-err-check
	if a, b, err := tripleReturn(); err != nil {
		_ = a
		_ = b
		return err
	}
	return nil
}

func okCustomNamedErr() error {
	// ok: shadowed-err-check
	if xErr := xFunc(newCtx()); xErr != nil {
		return xErr
	}
	return nil
}

func okCustomNamedErrEqualsNil() {
	// ok: shadowed-err-check
	if svrErr := someFunc(); svrErr == nil {
		fmt.Println("ok")
	}
}

func okNonErrorVariable() {
	// ok: shadowed-err-check
	if err := compute(); err > 0 {
		fmt.Println(err)
	}
}

func okNonErrorMultiAssign() {
	// ok: shadowed-err-check
	if v, ok := map[string]int{"a": 1}["a"]; ok {
		_ = v
	}
}

func okConditionUsesOtherBoolean() {
	flag := true
	// ok: shadowed-err-check
	if err := someFunc(); flag {
		_ = err
	}
}

// Variable names that merely contain `err` as a substring (e.g.
// `terraform`, `cherry`) must not be treated as error variables.
func okSubstringNotErrLike(cherry int) {
	// ok: shadowed-err-check
	if terraform := compute(); cherry > 0 {
		_ = terraform
	}
}

// Same substring-rejection rule applied to the CHECK side: LOCAL is
// err-like, but the variable being compared to nil is not.
func okCheckSideSubstringNotErrLike() {
	var terraform error
	// ok: shadowed-err-check
	if xErr := someFunc(); terraform != nil {
		_ = xErr
	}
}

// Single-letter `e` LOCAL — exercises the `e` branch of the regex.
func bugSingleLetterLocal(err error) error {
	// ruleid: shadowed-err-check
	if e := someFunc(); err != nil {
		return e
	}
	return nil
}

// Numeric-suffix `err1` LOCAL — exercises the `err\d*` branch.
func bugNumericSuffixLocal(err error) error {
	// ruleid: shadowed-err-check
	if err1 := someFunc(); err != nil {
		return err1
	}
	return nil
}

// Err-prefix CamelCase `errFoo` LOCAL — exercises the
// `err[A-Z][a-zA-Z0-9]*` branch.
func bugErrPrefixLocal(err error) error {
	// ruleid: shadowed-err-check
	if errFoo := someFunc(); err != nil {
		return errFoo
	}
	return nil
}

// Error-suffix `parseError` LOCAL — exercises the
// `[a-z][a-zA-Z0-9]*Error[a-zA-Z0-9]*` branch.
func bugErrorSuffixLocal(err error) error {
	// ruleid: shadowed-err-check
	if parseError := someFunc(); err != nil {
		return parseError
	}
	return nil
}

// Cross-name typo: both LOCAL and CHECK are err-like, but distinct
// identifiers. Canonical shadowed-check shape — declared `xErr` is
// silently ignored while the outer `yErr` is checked.
func bugCrossNameTypo(yErr error) error {
	// ruleid: shadowed-err-check
	if xErr := someFunc(); yErr != nil {
		return xErr
	}
	return nil
}

// Checking the tuple’s boolean result is intentional.
func okErrInFirstTuplePos() {
	tupleFn := func() (error, bool) { return nil, true }
	// ok: shadowed-err-check
	if err, ok := tupleFn(); ok {
		_ = err
	}
}

func compoundCheck(err error, retries int) {
	// ruleid: shadowed-err-check
	if xErr := someFunc(); err != nil && retries < 3 {
		_ = xErr
	}
}

func checkFirstOfTwoErrors() error {
	twoErrors := func() (error, error) { return nil, nil }
	// ok: shadowed-err-check
	if err, cleanupErr := twoErrors(); err != nil {
		return errors.Join(err, cleanupErr)
	}
	return nil
}

func reversedNilCheck(err error) error {
	// ruleid: shadowed-err-check
	if localErr := someFunc(); nil != err {
		return localErr
	}
	return nil
}

func checkBothErrors(err error) error {
	// ok: shadowed-err-check
	if localErr := someFunc(); err != nil && localErr != nil {
		return errors.Join(err, localErr)
	}
	return nil
}

func checkOuterAfterAssertion(v any, err error) error {
	// ruleid: shadowed-err-check
	if localErr, ok := v.(error); ok && err != nil {
		return localErr
	}
	return nil
}

func keepFirstError(c io.Closer, work func() error) (err error) {
	defer func() {
		// ok: shadowed-err-check
		if closeErr := c.Close(); err == nil {
			err = closeErr
		}
	}()
	return work()
}

func recordErrorCount(err error, errs []error) {
	// ok: shadowed-err-check
	if errCount := len(errs); err != nil {
		fmt.Println(errCount, err)
	}
}
