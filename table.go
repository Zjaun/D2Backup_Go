package main

import (
	"fmt"
	"strings"
)

type Table struct {
	sheet     [][]string
	formatted []string
	newEntry  bool
}

func NewTable() *Table {
	return &Table{
		sheet: make([][]string, 0),
	}
}

func (t *Table) AddColumn(col []string) {
	t.newEntry = true
	t.sheet = append(t.sheet, col)
}

func (t *Table) RemoveLastColumn() {
	t.sheet = t.sheet[:len(t.sheet)-1]
}

func (t *Table) ModifyCell(col, row int, val string) {
	t.newEntry = true
	t.sheet[col][row] = val
}

func (t *Table) Format() {
	t.newEntry = false
	rowLen := 0
	spaces := make([]int, 0)
	for _, col := range t.sheet {
		maxSpace := 0
		for _, cell := range col {
			length := len(cell)
			if maxSpace < length {
				maxSpace = length
			}
		}
		if rowLen < len(col) {
			rowLen = len(col)
		}
		maxSpace += 2
		spaces = append(spaces, maxSpace)
	}
	rows := make([]string, 0)
	for i := 0; i < rowLen; i++ {
		rows = append(rows, "")
	}
	for i, col := range t.sheet {
		for j, cell := range col {
			length := len(cell)
			space := spaces[i] - length
			leftSpaces := 1
			rightSpaces := int(space - 1)
			leftPad := strings.Repeat(" ", leftSpaces)
			rightPad := strings.Repeat(" ", rightSpaces)
			rows[j] += fmt.Sprintf("%s%s%s|", leftPad, cell, rightPad)
		}
	}
	t.formatted = rows
}

func (t *Table) DisplayTable() {
	if len(t.sheet) == 0 {
		return
	}
	if t.newEntry {
		t.Format()
	}
	for _, row := range t.formatted {
		Println(row)
	}
}
