//go:build !linux

package editor

import "context"

func start(context.Context, string, string, Project) (*Worker, error) { return nil, ErrUnavailable }
func Run(string, string) error                                        { return ErrUnavailable }
