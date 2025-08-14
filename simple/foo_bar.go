package simple

type Foo struct {
}

func NewFoo() *Foo {
	return &Foo{}
}

type Bar struct {
}

func NewBar() *Bar {
	return &Bar{}
}

// INFO: jadi kita tidak membuat sebuah function untuk Provider, langsung kita injectkan didalam sebuah struct
type FooBar struct {
	*Foo
	*Bar
}
