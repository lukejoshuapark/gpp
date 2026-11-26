// Copyright 2026 The G++ Authors. Portions copyright The Go Authors.
// Use of this source code is governed by a BSD-style license.

// This file implements type checking of G++ expect declarations:
// expect T implements I, J.

package types

import (
	"github.com/lukejoshuapark/gpp/src/toolchain/ast"
	. "github.com/lukejoshuapark/gpp/src/toolchain/internal/typeerrors"
)

// expectDecl checks that the type of d implements each of its interfaces.
// A generic type named without type arguments (List, or *List) is
// instantiated with its own type parameters, which are in scope in the
// interfaces: expect *List implements Container[T].
func (check *Checker) expectDecl(d *ast.ExpectDecl, file *Scope, version goVersion) {
	defer func(env environment) { check.environment = env }(check.environment)
	check.environment = environment{scope: file, version: version}

	T := check.expectType(d, file)
	for _, e := range d.Interfaces {
		I := check.typ(e)
		if !isValid(T) || !isValid(I) {
			continue
		}
		if !IsInterface(I) {
			check.errorf(e, InvalidIfaceAssign, "%s is not an interface", I)
			continue
		}
		var cause string
		if !check.implements(T, I, false, &cause) {
			check.errorf(e, InvalidIfaceAssign, "%s", cause)
		}
	}
}

// expectType returns the type of an expect declaration, instantiating a
// generic type named without type arguments with its own type parameters
// and opening a scope holding them.
func (check *Checker) expectType(d *ast.ExpectDecl, file *Scope) Type {
	base, ptr := ast.Unparen(d.Type), false
	if star, ok := base.(*ast.StarExpr); ok {
		base, ptr = ast.Unparen(star.X), true
	}
	switch base.(type) {
	case *ast.Ident, *ast.SelectorExpr:
	default:
		return check.typ(d.Type)
	}
	t := check.typInternal(base, nil)
	check.recordTypeAndValue(base, typexpr, t, nil)
	if n, _ := t.(*Named); n != nil && isGeneric(n) {
		scope := NewScope(file, d.Pos(), d.End(), "expect")
		check.recordScope(d, scope)
		var targs []Type
		for i := range n.TypeParams().Len() {
			tp := n.TypeParams().At(i)
			scope.insert(tp.obj.name, tp.obj)
			targs = append(targs, tp)
		}
		check.scope = scope
		t = check.instance(base.Pos(), n, targs, nil, check.context())
		check.recordTypeAndValue(base, typexpr, t, nil)
	} else if isGeneric(t) {
		check.errorf(base, WrongTypeArgCount, "cannot use generic type %s without instantiation", t)
		return Typ[Invalid]
	}
	if ptr && isValid(t) {
		t = NewPointer(t)
		check.recordTypeAndValue(d.Type, typexpr, t, nil)
	}
	return t
}
