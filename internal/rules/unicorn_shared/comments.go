// Go port of eslint-plugin-unicorn's comment checks (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
)

// HasCommentInRange reports whether any comment starts inside the range, at
// any depth: a comment between two tokens counts, not only a leading one.
func HasCommentInRange(file *ast.SourceFile, textRange core.TextRange) bool {
	s := scanner.NewScanner()
	s.SetText(file.Text())
	s.SetSkipTrivia(false)
	s.ResetTokenState(textRange.Pos())
	for {
		kind := s.Scan()
		if kind == ast.KindEndOfFile || s.TokenStart() >= textRange.End() {
			return false
		}
		if kind == ast.KindSingleLineCommentTrivia || kind == ast.KindMultiLineCommentTrivia {
			return true
		}
	}
}
