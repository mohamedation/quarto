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

	"github.com/mohamedation/quarto/core"
	"github.com/mohamedation/quarto/document"
	"github.com/mohamedation/quarto/forms"
)

// quarto_form_new creates a new empty AcroForm and returns its handle.
//
//export quarto_form_new
func quarto_form_new() C.uint64_t {
	return C.uint64_t(ht.store(forms.NewAcroForm()))
}

// quarto_form_add_text_field adds a text input field to the form at the given rectangle and page.
//
//export quarto_form_add_text_field
func quarto_form_add_text_field(formH C.uint64_t, name *C.char, x1, y1, x2, y2 C.double, pageIndex C.int32_t) C.int32_t {
	af, errCode := loadForm(formH)
	if errCode != errOK {
		return errCode
	}
	rect := [4]float64{float64(x1), float64(y1), float64(x2), float64(y2)}
	af.Add(forms.NewTextField(C.GoString(name), rect, int(pageIndex)))
	return errOK
}

// quarto_form_add_checkbox adds a checkbox field to the form at the given rectangle and page.
//
//export quarto_form_add_checkbox
func quarto_form_add_checkbox(formH C.uint64_t, name *C.char, x1, y1, x2, y2 C.double, pageIndex C.int32_t, checked C.int32_t) C.int32_t {
	af, errCode := loadForm(formH)
	if errCode != errOK {
		return errCode
	}
	rect := [4]float64{float64(x1), float64(y1), float64(x2), float64(y2)}
	af.Add(forms.NewCheckbox(C.GoString(name), rect, int(pageIndex), checked != 0))
	return errOK
}

// quarto_form_add_dropdown adds a dropdown (choice) field to the form with the given options.
//
//export quarto_form_add_dropdown
func quarto_form_add_dropdown(formH C.uint64_t, name *C.char, x1, y1, x2, y2 C.double, pageIndex C.int32_t, options **C.char, optCount C.int32_t) C.int32_t {
	af, errCode := loadForm(formH)
	if errCode != errOK {
		return errCode
	}
	rect := [4]float64{float64(x1), float64(y1), float64(x2), float64(y2)}
	n := int(optCount)
	if n < 0 || n > maxCArrayCount {
		setLastError(fmt.Sprintf("array count %d out of range [0, %d]", n, maxCArrayCount))
		return errInvalidArg
	}
	goOpts := make([]string, n)
	if n > 0 && options != nil {
		cArray := unsafe.Slice(options, n)
		for i := 0; i < n; i++ {
			goOpts[i] = C.GoString(cArray[i])
		}
	}
	af.Add(forms.NewDropdown(C.GoString(name), rect, int(pageIndex), goOpts))
	return errOK
}

// quarto_form_add_signature adds a digital signature field to the form at the given rectangle and page.
//
//export quarto_form_add_signature
func quarto_form_add_signature(formH C.uint64_t, name *C.char, x1, y1, x2, y2 C.double, pageIndex C.int32_t) C.int32_t {
	af, errCode := loadForm(formH)
	if errCode != errOK {
		return errCode
	}
	rect := [4]float64{float64(x1), float64(y1), float64(x2), float64(y2)}
	af.Add(forms.NewSignatureField(C.GoString(name), rect, int(pageIndex)))
	return errOK
}

// quarto_document_set_form attaches an AcroForm to the document.
//
//export quarto_document_set_form
func quarto_document_set_form(docH C.uint64_t, formH C.uint64_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	af, errCode := loadForm(formH)
	if errCode != errOK {
		return errCode
	}
	doc.SetAcroForm(af)
	return errOK
}

// quarto_form_free removes a form handle from the handle table.
//
//export quarto_form_free
func quarto_form_free(formH C.uint64_t) {
	ht.delete(uint64(formH))
}

// quarto_document_set_tagged enables or disables tagged PDF (accessibility) output.
//
//export quarto_document_set_tagged
func quarto_document_set_tagged(docH C.uint64_t, enabled C.int32_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	doc.SetTagged(enabled != 0)
	return errOK
}

// quarto_document_set_pdfa configures PDF/A conformance at the specified level.
//
//export quarto_document_set_pdfa
func quarto_document_set_pdfa(docH C.uint64_t, level C.int32_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	doc.SetPdfA(document.PdfAConfig{Level: document.PdfALevel(level)})
	return errOK
}

// quarto_document_set_encryption configures PDF encryption with user/owner passwords and an algorithm.
//
//export quarto_document_set_encryption
func quarto_document_set_encryption(docH C.uint64_t, userPw, ownerPw *C.char, algorithm C.int32_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	doc.SetEncryption(document.EncryptionConfig{
		Algorithm:     document.EncryptionAlgorithm(algorithm),
		UserPassword:  C.GoString(userPw),
		OwnerPassword: C.GoString(ownerPw),
	})
	return errOK
}

// quarto_document_set_encryption_with_permissions configures PDF encryption with permissions.
// permissions is a bitmask of QUARTO_PERM_* flags.
//
//export quarto_document_set_encryption_with_permissions
func quarto_document_set_encryption_with_permissions(docH C.uint64_t, userPw, ownerPw *C.char, algorithm, permissions C.int32_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	doc.SetEncryption(document.EncryptionConfig{
		Algorithm:     document.EncryptionAlgorithm(algorithm),
		UserPassword:  C.GoString(userPw),
		OwnerPassword: C.GoString(ownerPw),
		Permissions:   core.Permission(permissions),
	})
	return errOK
}

// quarto_document_set_auto_bookmarks enables or disables automatic bookmark generation from headings.
//
//export quarto_document_set_auto_bookmarks
func quarto_document_set_auto_bookmarks(docH C.uint64_t, enabled C.int32_t) C.int32_t {
	doc, errCode := loadDoc(docH)
	if errCode != errOK {
		return errCode
	}
	doc.SetAutoBookmarks(enabled != 0)
	return errOK
}

// loadForm retrieves a *forms.AcroForm from the handle table.
func loadForm(h C.uint64_t) (*forms.AcroForm, C.int32_t) {
	v := ht.load(uint64(h))
	if v == nil {
		setLastError("invalid form handle")
		return nil, errInvalidHandle
	}
	af, ok := v.(*forms.AcroForm)
	if !ok {
		setLastError(fmt.Sprintf("handle %d is not a form (type %T)", uint64(h), v))
		return nil, errTypeMismatch
	}
	return af, errOK
}
