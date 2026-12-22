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

	quartoimage "github.com/mohamedation/quarto/image"
	"github.com/mohamedation/quarto/layout"
)

// quarto_image_load_jpeg loads a JPEG image from a file path and returns its handle.
//
//export quarto_image_load_jpeg
func quarto_image_load_jpeg(path *C.char) C.uint64_t {
	img, err := quartoimage.LoadJPEG(C.GoString(path))
	if err != nil {
		setLastError(err.Error())
		return 0
	}
	return C.uint64_t(ht.store(img))
}

// quarto_image_load_png loads a PNG image from a file path and returns its handle.
//
//export quarto_image_load_png
func quarto_image_load_png(path *C.char) C.uint64_t {
	img, err := quartoimage.LoadPNG(C.GoString(path))
	if err != nil {
		setLastError(err.Error())
		return 0
	}
	return C.uint64_t(ht.store(img))
}

// quarto_image_parse_jpeg parses a JPEG image from in-memory bytes and returns its handle.
//
//export quarto_image_parse_jpeg
func quarto_image_parse_jpeg(data unsafe.Pointer, length C.int32_t) C.uint64_t {
	if data == nil || length <= 0 {
		setLastError("invalid image data")
		return 0
	}
	goData := C.GoBytes(data, C.int(length))
	img, err := quartoimage.NewJPEG(goData)
	if err != nil {
		setLastError(err.Error())
		return 0
	}
	return C.uint64_t(ht.store(img))
}

// quarto_image_parse_png parses a PNG image from in-memory bytes and returns its handle.
//
//export quarto_image_parse_png
func quarto_image_parse_png(data unsafe.Pointer, length C.int32_t) C.uint64_t {
	if data == nil || length <= 0 {
		setLastError("invalid image data")
		return 0
	}
	goData := C.GoBytes(data, C.int(length))
	img, err := quartoimage.NewPNG(goData)
	if err != nil {
		setLastError(err.Error())
		return 0
	}
	return C.uint64_t(ht.store(img))
}

// quarto_image_width returns the pixel width of an image.
//
//export quarto_image_width
func quarto_image_width(imgH C.uint64_t) C.int32_t {
	img, errCode := loadImage(imgH)
	if errCode != errOK {
		return 0
	}
	return C.int32_t(img.Width())
}

// quarto_image_height returns the pixel height of an image.
//
//export quarto_image_height
func quarto_image_height(imgH C.uint64_t) C.int32_t {
	img, errCode := loadImage(imgH)
	if errCode != errOK {
		return 0
	}
	return C.int32_t(img.Height())
}

// quarto_image_free removes an image handle from the handle table.
//
//export quarto_image_free
func quarto_image_free(imgH C.uint64_t) {
	ht.delete(uint64(imgH))
}

// quarto_page_add_image draws an image on a low-level page at the given position and size in points.
//
//export quarto_page_add_image
func quarto_page_add_image(pageH C.uint64_t, imgH C.uint64_t, x, y, w, h C.double) C.int32_t {
	page, errCode := loadPage(pageH)
	if errCode != errOK {
		return errCode
	}
	img, errCode := loadImage(imgH)
	if errCode != errOK {
		return errCode
	}
	page.AddImage(img, float64(x), float64(y), float64(w), float64(h))
	return errOK
}

// quarto_image_element_new wraps an image in a layout element for automatic pagination.
//
//export quarto_image_element_new
func quarto_image_element_new(imgH C.uint64_t) C.uint64_t {
	img, errCode := loadImage(imgH)
	if errCode != errOK {
		return 0
	}
	ie := layout.NewImageElement(img)
	return C.uint64_t(ht.store(ie))
}

// quarto_image_element_set_size sets the display width and height of an image element in points.
//
//export quarto_image_element_set_size
func quarto_image_element_set_size(ieH C.uint64_t, w, h C.double) C.int32_t {
	v := ht.load(uint64(ieH))
	if v == nil {
		setLastError("invalid image element handle")
		return errInvalidHandle
	}
	ie, ok := v.(*layout.ImageElement)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not an image element", uint64(ieH)))
		return errTypeMismatch
	}
	ie.SetSize(float64(w), float64(h))
	return errOK
}

// quarto_image_element_free removes an image element handle from the handle table.
//
//export quarto_image_element_free
func quarto_image_element_free(ieH C.uint64_t) {
	ht.delete(uint64(ieH))
}

// loadImage retrieves a *quartoimage.Image from the handle table.
func loadImage(h C.uint64_t) (*quartoimage.Image, C.int32_t) {
	v := ht.load(uint64(h))
	if v == nil {
		setLastError("invalid image handle")
		return nil, errInvalidHandle
	}
	img, ok := v.(*quartoimage.Image)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not an image (type %T)", uint64(h), v))
		return nil, errTypeMismatch
	}
	return img, errOK
}
