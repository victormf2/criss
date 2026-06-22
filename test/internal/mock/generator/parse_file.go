package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

func ParseFile(filename string) (*File, error) {
	fset := token.NewFileSet()
	parseCtx := &parseContext{
		fset: fset,
	}

	fileNode, err := parseCtx.getFileNode(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to get file ast: %v", err)
	}

	pkg, err := getPackage(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to get file package: %v", err)
	}

	imports, err := parseCtx.getImports(fileNode)
	if err != nil {
		return nil, fmt.Errorf("failed to get file imports: %v", err)
	}

	exportedInterfaces, err := parseCtx.getExportedInterfaces(fileNode)
	if err != nil {
		return nil, fmt.Errorf("failed to get exported interfaces: %v", err)
	}

	file := &File{
		Package:            pkg,
		ExportedInterfaces: exportedInterfaces,
		Imports:            imports,
	}
	return file, nil
}

type parseContext struct {
	fset *token.FileSet
}

func (p *parseContext) getFileNode(filename string) (*ast.File, error) {
	file, err := parser.ParseFile(p.fset, filename, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %v", err)
	}
	return file, nil
}

func getPackage(filename string) (*Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName,
		Dir:  filepath.Dir(filename),
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to load package: %v", err)
	}

	if len(pkgs) != 1 {
		return nil, fmt.Errorf("found %d packages when it should be only 1", len(pkgs))
	}

	pkg := &Package{
		Alias: pkgs[0].Name,
		Path:  pkgs[0].PkgPath,
	}

	return pkg, nil
}

func (p *parseContext) getImports(fileNode *ast.File) ([]string, error) {
	imports := []string{}
	for i, imp := range fileNode.Imports {
		importStr, err := p.nodeString(imp)
		if err != nil {
			return nil, fmt.Errorf("failed to get node string for import %d: %v", i, err)
		}
		imports = append(imports, importStr)
	}
	return imports, nil
}

func (p *parseContext) getExportedInterfaces(fileNode *ast.File) ([]*Interface, error) {
	interfaces := []*Interface{}

	for _, decl := range fileNode.Decls {
		typeSpec, ok := p.getTypeSpec(decl)
		if !ok {
			continue
		}
		interfaceType, ok := p.getExportedInterfaceType(typeSpec)
		if !ok {
			continue
		}

		name := p.getInterfaceName(typeSpec)
		methods, err := p.getInterfaceMethods(interfaceType)
		if err != nil {
			return nil, fmt.Errorf("failed to get interface %s methods: %v", name, err)
		}

		itf := &Interface{
			Type: &Type{
				Name: name,
			},
			Name:    name,
			Methods: methods,
		}

		interfaces = append(interfaces, itf)
	}

	return interfaces, nil
}

func (p *parseContext) getExportedInterfaceType(typeSpec *ast.TypeSpec) (*ast.InterfaceType, bool) {
	if !typeSpec.Name.IsExported() {
		return nil, false
	}
	interfaceType, ok := typeSpec.Type.(*ast.InterfaceType)
	if !ok {
		return nil, false
	}
	return interfaceType, true
}

func (p *parseContext) getTypeSpec(decl ast.Decl) (*ast.TypeSpec, bool) {
	genDecl, ok := decl.(*ast.GenDecl)
	if !ok {
		return nil, false
	}
	if genDecl.Tok != token.TYPE {
		return nil, false
	}
	typeSpec := genDecl.Specs[0].(*ast.TypeSpec)
	return typeSpec, true
}

func (p *parseContext) getInterfaceName(typeSpec *ast.TypeSpec) string {
	return typeSpec.Name.Name
}

func (p *parseContext) getInterfaceMethods(interfaceType *ast.InterfaceType) ([]*Method, error) {
	methods := []*Method{}

	for i, field := range interfaceType.Methods.List {

		name, err := p.getFieldName(field)
		if err != nil {
			return nil, fmt.Errorf("failed to get method %d name: %v", i, err)
		}

		funcType, ok := field.Type.(*ast.FuncType)
		if !ok {
			return nil, fmt.Errorf("field %s is not a function", name)
		}

		parameters, err := p.getFuncParameters(funcType)
		if err != nil {
			return nil, fmt.Errorf("failed to get method %s parameters: %v", name, err)
		}

		returnTypes, err := p.getFuncReturnTypes(funcType)

		method := &Method{
			Name:        name,
			Parameters:  parameters,
			ReturnTypes: returnTypes,
		}
		methods = append(methods, method)
	}

	return methods, nil
}

func (p *parseContext) getFuncParameters(funcType *ast.FuncType) ([]*Parameter, error) {
	parameters := []*Parameter{}
	if funcType.Params == nil {
		return parameters, nil
	}

	for i, field := range funcType.Params.List {

		name, err := p.getFieldName(field)
		if err != nil {
			return nil, fmt.Errorf("failed to get parameter %d name: %v", i, err)
		}

		typ, err := p.getFieldType(field)
		if err != nil {
			return nil, fmt.Errorf("failed to get parameter %s type: %v", name, err)
		}

		parameter := &Parameter{
			Name: name,
			Type: typ,
		}
		parameters = append(parameters, parameter)
	}

	return parameters, nil
}

func (p *parseContext) getFuncReturnTypes(funcType *ast.FuncType) ([]*Type, error) {
	returnTypes := []*Type{}
	if funcType.Results == nil {
		return returnTypes, nil
	}
	for i, field := range funcType.Results.List {
		typ, err := p.getFieldType(field)
		if err != nil {
			return nil, fmt.Errorf("failed to get return %d type: %v", i, err)
		}

		returnTypes = append(returnTypes, typ)
	}

	return returnTypes, nil
}

func (p *parseContext) getFieldName(field *ast.Field) (string, error) {
	if len(field.Names) != 1 {
		return "", fmt.Errorf("field must have 1 name but got %d", len(field.Names))
	}

	return field.Names[0].Name, nil
}

func (p *parseContext) getFieldType(field *ast.Field) (*Type, error) {
	name, err := p.nodeString(field.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to get field type node string: %v", err)
	}

	typ := &Type{
		Name: name,
	}
	return typ, nil
}

func (p *parseContext) nodeString(node any) (string, error) {
	var buf bytes.Buffer
	err := format.Node(&buf, p.fset, node)
	if err != nil {
		return "", fmt.Errorf("failed to format node: %v", err)
	}

	str := buf.String()
	return str, nil
}
