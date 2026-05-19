// Package gopangocairo re-exports the cairo and pango bindings from
// github.com/gotk3/gotk3, with their glib import rewritten to
// github.com/go-gst/go-glib so they share the same glib bindings as go-gst.
//
// The cairo/ and pango/ directories are generated from the gotk3 submodule.
// Do not edit them by hand. To refresh:
//
//	git -C gotk3 pull --ff-only
//	go generate ./...
package gopangocairo

//go:generate rm -rf cairo pango
//go:generate cp -a gotk3/cairo ./cairo
//go:generate cp -a gotk3/pango ./pango
//go:generate gofmt -r "\"github.com/gotk3/gotk3/glib\" -> \"github.com/go-gst/go-glib/glib\"" -w ./cairo ./pango
//go:generate gofmt -r "\"github.com/gotk3/gotk3/cairo\" -> \"github.com/vopenia-io/go-pangocairo/cairo\"" -w ./pango
// Patch incompatible glib API signatures (missing bindings are handled in the go-glib fork, not here):
//   - GValueMarshaler: gotk3 uses func(uintptr), go-glib uses func(unsafe.Pointer)
//   - glib.Wrap*: gotk3 takes uintptr, go-glib takes unsafe.Pointer — peel the outer uintptr(...) wrap
//go:generate bash -c "find cairo pango -name '*.go' -print0 | xargs -0 sed -i 's/(p uintptr) (interface{}, error)/(p unsafe.Pointer) (interface{}, error)/g'"
//go:generate gofmt -r "glib.WrapSList(uintptr(unsafe.Pointer(x))) -> glib.WrapSList(unsafe.Pointer(x))" -w ./cairo ./pango
//go:generate go mod tidy
