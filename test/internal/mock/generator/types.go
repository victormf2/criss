package generator

type GenerateMockConfig struct {
	SourceFilename      string
	DestinationFilename string
}

type TemplateData struct {
	PackageName string
	Interfaces  []*Interface
	Imports     []string
}

type File struct {
	ExportedInterfaces []*Interface
	Package            *Package
	Imports            []string
}

type Interface struct {
	Name    string
	Type    *Type
	Methods []*Method
}

type Method struct {
	Name        string
	Parameters  []*Parameter
	ReturnTypes []*Type
}

type Parameter struct {
	Name string
	Type *Type
}

type Type struct {
	Name string
}

type Package struct {
	Path  string
	Alias string
}
