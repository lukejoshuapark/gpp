package lower

import (
	"go/token"

	"github.com/lukejoshuapark/gpp/src/toolchain/ast"
	"github.com/lukejoshuapark/gpp/src/toolchain/types"
)

// expectDecl lowers expect T implements I, J (checked by the type
// checker) to a function that assigns a T to each interface:
//
//	func _[P C]() {
//		var v T
//		var _ I = v
//		var _ J = v
//	}
//
// The type parameters are those of a generic T named without type
// arguments; a function, unlike a package-level var, can declare them.
func (l *lowerer) expectDecl(d *ast.ExpectDecl) *ast.FuncDecl {
	pos := d.Expect
	tv, ok := l.info.Types[d.Type]
	if !ok {
		tv, ok = l.info.Types[ast.Unparen(d.Type)]
	}
	if !ok || tv.Type == nil {
		l.errorf(pos, "internal error: no type for expect declaration")
		return &ast.FuncDecl{Name: &ast.Ident{NamePos: pos, Name: "_"}, Type: &ast.FuncType{Func: pos, Params: &ast.FieldList{}}}
	}
	ft := &ast.FuncType{Func: pos, Params: &ast.FieldList{Opening: pos, Closing: pos}}
	typ := d.Type
	if _, generic := l.info.Scopes[d]; generic {
		t := tv.Type
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if n, ok := t.(*types.Named); ok {
			tps := n.Origin().TypeParams()
			ft.TypeParams = &ast.FieldList{Opening: pos, Closing: pos}
			var args []ast.Expr
			for i := range tps.Len() {
				tp := tps.At(i)
				ft.TypeParams.List = append(ft.TypeParams.List, &ast.Field{
					Names: []*ast.Ident{{NamePos: pos, Name: tp.Obj().Name()}},
					Type:  l.typeExpr(tp.Constraint(), pos),
				})
				args = append(args, &ast.Ident{NamePos: pos, Name: tp.Obj().Name()})
			}
			// List -> List[P, Q], keeping a *
			base := ast.Unparen(typ)
			star, _ := base.(*ast.StarExpr)
			if star != nil {
				base = ast.Unparen(star.X)
			}
			typ = &ast.IndexListExpr{X: base, Lbrack: base.End(), Indices: args, Rbrack: base.End()}
			if star != nil {
				typ = &ast.StarExpr{Star: star.Star, X: typ}
			}
		}
	}
	v := l.temp(pos, "v")
	body := &ast.BlockStmt{Lbrace: pos, Rbrace: d.End()}
	body.List = append(body.List, &ast.DeclStmt{Decl: &ast.GenDecl{TokPos: pos, Tok: token.VAR, Specs: []ast.Spec{
		&ast.ValueSpec{Names: []*ast.Ident{v}, Type: typ},
	}}})
	for _, iface := range d.Interfaces {
		body.List = append(body.List, &ast.DeclStmt{Decl: &ast.GenDecl{TokPos: iface.Pos(), Tok: token.VAR, Specs: []ast.Spec{
			&ast.ValueSpec{Names: []*ast.Ident{{NamePos: iface.Pos(), Name: "_"}}, Type: iface, Values: []ast.Expr{ident(v)}},
		}}})
	}
	return &ast.FuncDecl{Doc: d.Doc, Name: &ast.Ident{NamePos: pos, Name: "_"}, Type: ft, Body: body}
}
