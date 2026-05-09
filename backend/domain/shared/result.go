package shared

import "errors"

type Result[T any, E error] struct {
	value T
	err   E
	isErr bool
}

func Ok[T any, E error](value T) Result[T, E] {
	return Result[T, E]{value: value, isErr: false}
}

func Err[T any, E error](err E) Result[T, E] {
	return Result[T, E]{err: err, isErr: true}
}

func (r Result[T, E]) IsErr() bool {
	return r.isErr
}

func (r Result[T, E]) Unwrap() T {
	if r.isErr {
		panic("cannot unwrap error result")
	}
	return r.value
}

func (r Result[T, E]) UnwrapErr() E {
	if !r.isErr {
		var zero E
		return zero
	}
	return r.err
}

func (r Result[T, E]) Expect(msg string) T {
	if r.isErr {
		panic(msg)
	}
	return r.value
}

func (r Result[T, E]) ExpectErr(msg string) E {
	if !r.isErr {
		panic(msg)
	}
	return r.err
}

var ErrUnexpected = errors.New("unexpected error")
