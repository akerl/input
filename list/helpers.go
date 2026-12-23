package list

import (
	"errors"
	"fmt"
	"slices"
)

// WithInputString returns either the default or the result of a user prompt
//
//revive:disable-next-line:line-length-limit
//revive:disable-next-line:cognitive-complexity
func WithInputString(p Prompt, options []string, val, msg string) (string, error) {
	logger.InfoMsg("running WithInputString helper")
	if val != "" {
		logger.DebugMsgf("value provided: %s", val)
		for _, item := range options {
			if item == val {
				return val, nil
			}
		}
		return "", fmt.Errorf("user provided selection not found: %s", val)
	}
	if len(options) == 1 {
		logger.DebugMsgf("only one option provided: %s", options[0])
		return options[0], nil
	}

	slices.Sort(options)
	os := make(OptionSet, len(options))
	for index, option := range options {
		os[index] = Option{Name: option}
	}
	index, err := p.Execute(msg, os)
	if err != nil {
		return "", err
	}
	return options[index], nil
}

// WithInputSlice filters options based on a provided slice and then performs a
// WithInputString prompt
//
//revive:disable-next-line:cognitive-complexity
//revive:disable-next-line:line-length-limit
func WithInputSlice(p Prompt, options, filterList []string, msg string) (string, error) {
	logger.InfoMsg("running WithInputSlice helper")
	switch len(filterList) {
	case 0:
		logger.DebugMsg("empty input list provided")
		return WithInputString(p, options, "", msg)
	case 1:
		logger.DebugMsg("single-item input list provided")
		return WithInputString(p, options, filterList[0], msg)
	default:
		var matchList []string
		for _, item := range filterList {
			for _, option := range options {
				if option == item {
					matchList = append(matchList, item)
					break
				}
			}
		}
		if len(matchList) == 0 {
			return "", errors.New("no matching options found")
		}
		return WithInputString(p, matchList, "", msg)
	}
}
