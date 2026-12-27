package rl_test

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCullFaceModes(t *testing.T) {
	// Verify the exported constants match rlCullMode in rlgl.h, rather than
	// the OpenGL GL_FRONT and GL_BACK values.
	var front, back int32 = rl.CullFaceFront, rl.CullFaceBack
	if front != 0 || back != 1 {
		t.Fatalf("cull face modes = (%d, %d), want (0, 1)", front, back)
	}
}
