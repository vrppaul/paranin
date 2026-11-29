package main

import (
	"go/types"
	"slices"
)

// isAskedFor reports whether the declared thing is a method that an interface fixes the name and shape of, on a type
// that implements it. An interface's own method is not one.
func isAskedFor(declared types.Object, interfaces []*types.Interface) bool {
	method, isMethod := declared.(*types.Func)
	if !isMethod || method.Signature().Recv() == nil {
		return false
	}
	receiver := method.Signature().Recv().Type()
	if types.IsInterface(receiver) {
		return false
	}
	return slices.ContainsFunc(interfaces, func(asking *types.Interface) bool {
		return asksFor(asking, method.Name()) && (types.Implements(receiver, asking) || types.Implements(types.NewPointer(receiver), asking))
	})
}

func asksFor(asking *types.Interface, name string) bool {
	for method := range asking.Methods() {
		if method.Name() == name {
			return true
		}
	}
	return false
}

// interfacesInScope returns the interfaces the package and its imports declare, and error.
func interfacesInScope(checked *types.Package) []*types.Interface {
	interfaces := slices.Concat(interfacesIn(types.Universe), interfacesIn(checked.Scope()))
	for _, imported := range checked.Imports() {
		interfaces = append(interfaces, interfacesIn(imported.Scope())...)
	}
	return interfaces
}

// interfacesIn returns the interfaces a scope declares.
func interfacesIn(scope *types.Scope) []*types.Interface {
	interfaces := []*types.Interface{}
	for _, name := range scope.Names() {
		typeName, isTypeName := scope.Lookup(name).(*types.TypeName)
		if !isTypeName {
			continue
		}
		if declared, isInterface := typeName.Type().Underlying().(*types.Interface); isInterface {
			interfaces = append(interfaces, declared)
		}
	}
	return interfaces
}
