// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

//go:build cgo && !js && !wasm

package main

/*
#include <stdint.h>
*/
import "C"
import (
	"fmt"
	"unsafe"

	"github.com/mohamedation/quarto/layout"
)

// quarto_table_new creates an empty table element and returns its handle.
//
//export quarto_table_new
func quarto_table_new() C.uint64_t {
	t := layout.NewTable()
	return C.uint64_t(ht.store(t))
}

// quarto_table_set_column_widths sets the relative column widths for the table.
//
//export quarto_table_set_column_widths
func quarto_table_set_column_widths(tH C.uint64_t, widths *C.double, count C.int32_t) C.int32_t {
	t, errCode := loadTable(tH)
	if errCode != errOK {
		return errCode
	}
	n := int(count)
	if !checkCArray(unsafe.Pointer(widths), n) {
		return errInvalidArg
	}
	goWidths := make([]float64, n)
	ptr := unsafe.Slice(widths, n)
	for i := 0; i < n; i++ {
		goWidths[i] = float64(ptr[i])
	}
	t.SetColumnWidths(goWidths)
	return errOK
}

// quarto_table_set_border_collapse enables or disables border collapsing between adjacent cells.
//
//export quarto_table_set_border_collapse
func quarto_table_set_border_collapse(tH C.uint64_t, enabled C.int32_t) C.int32_t {
	t, errCode := loadTable(tH)
	if errCode != errOK {
		return errCode
	}
	t.SetBorderCollapse(enabled != 0)
	return errOK
}

// quarto_table_add_row appends a new body row to the table and returns its handle.
//
//export quarto_table_add_row
func quarto_table_add_row(tH C.uint64_t) C.uint64_t {
	t, errCode := loadTable(tH)
	if errCode != errOK {
		return 0
	}
	row := t.AddRow()
	return C.uint64_t(ht.store(row))
}

// quarto_table_add_header_row appends a header row that repeats on each page and returns its handle.
//
//export quarto_table_add_header_row
func quarto_table_add_header_row(tH C.uint64_t) C.uint64_t {
	t, errCode := loadTable(tH)
	if errCode != errOK {
		return 0
	}
	row := t.AddHeaderRow()
	return C.uint64_t(ht.store(row))
}

// quarto_row_add_cell adds a text cell to a row using a standard font and returns the cell handle.
//
//export quarto_row_add_cell
func quarto_row_add_cell(rowH C.uint64_t, text *C.char, fontH C.uint64_t, fontSize C.double) C.uint64_t {
	row, errCode := loadRow(rowH)
	if errCode != errOK {
		return 0
	}
	f, errCode := loadStandardFont(fontH)
	if errCode != errOK {
		return 0
	}
	cell := row.AddCell(C.GoString(text), f, float64(fontSize))
	return C.uint64_t(ht.store(cell))
}

// quarto_row_add_cell_embedded adds a text cell to a row using an embedded font and returns the cell handle.
//
//export quarto_row_add_cell_embedded
func quarto_row_add_cell_embedded(rowH C.uint64_t, text *C.char, fontH C.uint64_t, fontSize C.double) C.uint64_t {
	row, errCode := loadRow(rowH)
	if errCode != errOK {
		return 0
	}
	ef, errCode := loadEmbeddedFont(fontH)
	if errCode != errOK {
		return 0
	}
	cell := row.AddCellEmbedded(C.GoString(text), ef, float64(fontSize))
	return C.uint64_t(ht.store(cell))
}

// quarto_row_add_cell_element adds a cell containing a layout element to a row and returns the cell handle.
//
//export quarto_row_add_cell_element
func quarto_row_add_cell_element(rowH C.uint64_t, elemH C.uint64_t) C.uint64_t {
	row, errCode := loadRow(rowH)
	if errCode != errOK {
		return 0
	}
	v := ht.load(uint64(elemH))
	if v == nil {
		setLastError("invalid element handle")
		return 0
	}
	elem, ok := v.(layout.Element)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not a layout element", uint64(elemH)))
		return 0
	}
	cell := row.AddCellElement(elem)
	return C.uint64_t(ht.store(cell))
}

// quarto_cell_set_align sets the text alignment within a table cell.
//
//export quarto_cell_set_align
func quarto_cell_set_align(cH C.uint64_t, align C.int32_t) C.int32_t {
	cell, errCode := loadCell(cH)
	if errCode != errOK {
		return errCode
	}
	cell.SetAlign(layout.Align(align))
	return errOK
}

// quarto_cell_set_padding sets uniform padding on all sides of a table cell in points.
//
//export quarto_cell_set_padding
func quarto_cell_set_padding(cH C.uint64_t, padding C.double) C.int32_t {
	cell, errCode := loadCell(cH)
	if errCode != errOK {
		return errCode
	}
	cell.SetPadding(float64(padding))
	return errOK
}

// quarto_cell_set_background sets the background color of a table cell using RGB values in [0,1].
//
//export quarto_cell_set_background
func quarto_cell_set_background(cH C.uint64_t, r, g, b C.double) C.int32_t {
	cell, errCode := loadCell(cH)
	if errCode != errOK {
		return errCode
	}
	cell.SetBackground(layout.RGB(float64(r), float64(g), float64(b)))
	return errOK
}

// quarto_cell_set_colspan sets the number of columns a cell spans.
//
//export quarto_cell_set_colspan
func quarto_cell_set_colspan(cH C.uint64_t, n C.int32_t) C.int32_t {
	cell, errCode := loadCell(cH)
	if errCode != errOK {
		return errCode
	}
	cell.SetColspan(int(n))
	return errOK
}

// quarto_cell_set_rowspan sets the number of rows a cell spans.
//
//export quarto_cell_set_rowspan
func quarto_cell_set_rowspan(cH C.uint64_t, n C.int32_t) C.int32_t {
	cell, errCode := loadCell(cH)
	if errCode != errOK {
		return errCode
	}
	cell.SetRowspan(int(n))
	return errOK
}

// quarto_row_free removes a row handle from the handle table.
//
//export quarto_row_free
func quarto_row_free(rowH C.uint64_t) {
	ht.delete(uint64(rowH))
}

// quarto_cell_free removes a cell handle from the handle table.
//
//export quarto_cell_free
func quarto_cell_free(cH C.uint64_t) {
	ht.delete(uint64(cH))
}

// quarto_table_free removes a table handle from the handle table.
//
//export quarto_table_free
func quarto_table_free(tH C.uint64_t) {
	ht.delete(uint64(tH))
}

// loadTable retrieves a *layout.Table from the handle table.
func loadTable(h C.uint64_t) (*layout.Table, C.int32_t) {
	v := ht.load(uint64(h))
	if v == nil {
		setLastError("invalid table handle")
		return nil, errInvalidHandle
	}
	t, ok := v.(*layout.Table)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not a table (type %T)", uint64(h), v))
		return nil, errTypeMismatch
	}
	return t, errOK
}

// loadRow retrieves a *layout.Row from the handle table.
func loadRow(h C.uint64_t) (*layout.Row, C.int32_t) {
	v := ht.load(uint64(h))
	if v == nil {
		setLastError("invalid row handle")
		return nil, errInvalidHandle
	}
	r, ok := v.(*layout.Row)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not a row (type %T)", uint64(h), v))
		return nil, errTypeMismatch
	}
	return r, errOK
}

// quarto_table_set_direction sets the table's column order direction.
// Values: 0 = auto, 1 = left-to-right, 2 = right-to-left. RTL reverses
// the column order so the first added cell appears on the right.
//
//export quarto_table_set_direction
func quarto_table_set_direction(tH C.uint64_t, dir C.int32_t) C.int32_t {
	t, errCode := loadTable(tH)
	if errCode != errOK {
		return errCode
	}
	t.SetDirection(layoutDirectionFromC(dir))
	return errOK
}

// loadCell retrieves a *layout.Cell from the handle table.
func loadCell(h C.uint64_t) (*layout.Cell, C.int32_t) {
	v := ht.load(uint64(h))
	if v == nil {
		setLastError("invalid cell handle")
		return nil, errInvalidHandle
	}
	c, ok := v.(*layout.Cell)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not a cell (type %T)", uint64(h), v))
		return nil, errTypeMismatch
	}
	return c, errOK
}
