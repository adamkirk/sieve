package common

import (
	"fmt"
)

type ErrInvalidSemVerValue struct {
	Value string
}

func (err ErrInvalidSemVerValue) Error() string {
	return fmt.Sprintf("invalid semver value given: %s", err.Value)
}

type ErrVersionNotFound struct {
	Version string
}

func (err ErrVersionNotFound) Error() string {
	return fmt.Sprintf("version did not exist: %s", err.Version)
}

type ErrUnexpectedApiError struct {
	Msg string
}

func (err ErrUnexpectedApiError) Error() string {
	return fmt.Sprintf("unexpected API error: %s", err.Msg)
}

type ErrRateLimitedByApi struct {
	Api string
}

func (err ErrRateLimitedByApi) Error() string {
	return fmt.Sprintf("rate limit exceeded for '%s'", err.Api)
}

type ErrUnsupportedOS struct {
	OS string
}

func (err ErrUnsupportedOS) Error() string {
	return fmt.Sprintf("unsupported OS: %s", err.OS)
}

type ErrUnsupportedArchitecture struct {
	Arch string
}

func (err ErrUnsupportedArchitecture) Error() string {
	return fmt.Sprintf("unsupported architecture: %s", err.Arch)
}

type ErrInvalidArchive struct{}

func (err ErrInvalidArchive) Error() string {
	return "invalid archive used"
}

type ErrArgumentRequired struct {
	Name  string
	Index int
}

func (err ErrArgumentRequired) Error() string {
	return fmt.Sprintf("the '%s' argument must be supplied at position %d", err.Name, err.Index)
}

type ErrTooManyArguments struct {
	Expected int
}

func (err ErrTooManyArguments) Error() string {
	return fmt.Sprintf("too many arguments supplied, expected only %d", err.Expected)
}

type ErrInvalidInput struct {
	To  string
	Msg string
}

func (err ErrInvalidInput) Error() string {
	return fmt.Sprintf("invalid input to '%s': %s", err.To, err.Msg)
}

type ErrFileNotFound struct {
	Path string
}

func (err ErrFileNotFound) Error() string {
	return fmt.Sprintf("file not found: %s", err.Path)
}

type ErrConfigIsNotValidYAML struct {
	Path       string
	ParseError string
}

func (err ErrConfigIsNotValidYAML) Error() string {
	return fmt.Sprintf("config at '%s' was not valid yaml: %s", err.Path, err.ParseError)
}
