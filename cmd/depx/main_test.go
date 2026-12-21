package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRun(t *testing.T) {
	Convey("Given a source file with a factory struct", t, func() {
		dir := t.TempDir()
		src := filepath.Join(dir, "factory.go")
		So(writeFile(dir, "factory.go", []byte(factorySrc)), ShouldBeNil)
		var stderr bytes.Buffer

		Convey("When run with -type and -file", func() {
			err := run([]string{"-type", "factory", "-return", "Factory", "-file", src}, "", &stderr)

			Convey("Then it writes the Deps file next to the source", func() {
				So(err, ShouldBeNil)
				out, readErr := readFile(filepath.Join(dir, "factory_deps.go"))
				So(readErr, ShouldBeNil)
				So(string(out), ShouldContainSubstring, "type FactoryDeps struct")
				So(stderr.String(), ShouldContainSubstring, "depx: wrote")
			})
		})

		Convey("When run under go:generate with only -type", func() {
			err := run([]string{"-type", "factory"}, src, &stderr)

			Convey("Then it reads the file from $GOFILE", func() {
				So(err, ShouldBeNil)
			})
		})

		Convey("When run without -type", func() {
			err := run([]string{"-file", src}, "", &stderr)

			Convey("Then it reports the missing flag", func() {
				So(errors.Is(err, errNoType), ShouldBeTrue)
			})
		})

		Convey("When run without -file outside go:generate", func() {
			err := run([]string{"-type", "factory"}, "", &stderr)

			Convey("Then it reports the missing flag", func() {
				So(errors.Is(err, errNoFile), ShouldBeTrue)
			})
		})

		Convey("When the type is not in the file", func() {
			err := run([]string{"-type", "missing", "-file", src}, "", &stderr)

			Convey("Then it reports that the type is not found", func() {
				So(errors.Is(err, errTypeNotFound), ShouldBeTrue)
			})
		})

		Convey("When a name would write outside the output folder", func() {
			err := writeFile(dir, "../escape_deps.go", []byte("package x\n"))

			Convey("Then the os.Root refuses the write", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}
