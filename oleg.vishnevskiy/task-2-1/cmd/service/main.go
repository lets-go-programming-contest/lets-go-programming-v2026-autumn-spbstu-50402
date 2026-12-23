package main

import (
	"errors"
	"fmt"
)

const (
	minVal = 1
	maxVal = 1000
	minTemp = 15
	maxTemp = 30
	noTemp  = -1
	moreEq = ">="
	lessEq = "<="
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
	for i := 0; i < n; i++ {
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
	for i := 0; i < k; i++ {
		op, val, err := readSign()
		if err != nil {
			return err
		}
		if err := updateBounds(op, val, &minT, &maxT); err != nil {
			return err
		}
		fmt.Println(checkOptimal(minT, maxT))
	}
	return nil
}

func readCount() (int, error) {
	var v int
	if _, err := fmt.Scan(&v); err != nil {
		return 0, errInvalidFmt
	}
	if v < minVal {
		return 0, errInvalidFmt
	}
	if v > maxVal {
		return 0, errValTooHigh
	}
	return v, nil
}

func readSign() (string, int, error) {
	var op string
	if _, err := fmt.Scan(&op); err != nil {
		return "", 0, errInvalidFmt
	}
	if op != moreEq && op != lessEq {
		return "", 0, errInvalidFmt
	}
	var val int
	if _, err := fmt.Scan(&val); err != nil {
		return "", 0, errInvalidFmt
	}
	return op, val, nil
}

func updateBounds(op string, val int, minT, maxT *int) error {
	switch op {
	case moreEq:
		if val > *minT {
			*minT = val
		}
	case lessEq:
		if val < *maxT {
			*maxT = val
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
