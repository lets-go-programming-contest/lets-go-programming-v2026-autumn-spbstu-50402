package main

import (
	"errors"
	"fmt"
)

const (
	minVal  = 1
	maxVal  = 1000
	minTemp = 15
	maxTemp = 30
	noTemp  = -1
	moreEq  = ">="
	lessEq  = "<="
)

var (
	errValTooHigh = errors.New("value too big")
	errInvalidFmt = errors.New("wrong input format")
)

func run() error {
	n, err := readCount()
	if err != nil {
		return err
	}

	for range n {
		k, err := readCount()
		if err != nil {
			return err
		}

		if err := calcDepartment(k); err != nil {
			return err
		}
	}

	return nil
}

func calcDepartment(k int) error {
	minT, maxT := minTemp, maxTemp

	for range k {
		operator, value, err := readSign()
		if err != nil {
			return err
		}

		if err := updateBounds(operator, value, &minT, &maxT); err != nil {
			return err
		}

		fmt.Println(checkOptimal(minT, maxT))
	}

	return nil
}

func readCount() (int, error) {
	var value int

	if _, err := fmt.Scan(&value); err != nil {
		return 0, errInvalidFmt
	}

	if value < minVal {
		return 0, errInvalidFmt
	}

	if value > maxVal {
		return 0, errValTooHigh
	}

	return value, nil
}

func readSign() (string, int, error) {
	var operator string

	if _, err := fmt.Scan(&operator); err != nil {
		return "", 0, errInvalidFmt
	}

	if operator != moreEq && operator != lessEq {
		return "", 0, errInvalidFmt
	}

	var value int

	if _, err := fmt.Scan(&value); err != nil {
		return "", 0, errInvalidFmt
	}

	return operator, value, nil
}

func updateBounds(operator string, value int, minT, maxT *int) error {
	switch operator {
	case moreEq:
		if value > *minT {
			*minT = value
		}
	case lessEq:
		if value < *maxT {
			*maxT = value
		}
	default:
		return errInvalidFmt
	}

	return nil
}

func checkOptimal(minT, maxT int) int {
	if minT > maxT {
		return noTemp
	}

	return minT
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
	}
}
