//go:build !linux

package editor

import "context"

func start(context.Context, string, string, string) (*Worker, error) { return nil, ErrUnavailable }
func Run(string, string) error                                       { return ErrUnavailable }
