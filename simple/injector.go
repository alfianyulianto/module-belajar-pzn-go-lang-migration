//INFO: ketika menambahkan kode program dibawah ini maka ketika aplikais kita dibuild file ini tidak akan dimasukan kedalam hasil build
//INFO: file ini digunakan Google Wire untuk auto generate dependency injection
//go:build wireinject
// +build wireinject

package simple

import (
	"github.com/google/wire"
	//"io"
	//"os"
)

// INFO: secara otomatis Google Wire akan menambahkan parameter isError di beberapa Provider yang membutuhkan parameter tersebut
// INFO: NewSimpleRepository membuthkan parameter isError
// INFO: Injector Parameter
func InitializedService(isError bool) (*SimpleService, error) {
	wire.Build(NewSimpleRepository, NewSimpleService)
	return nil, nil
}

// INFO: Injector Multiple Binding
func InitializedDatabaseRepository() *DatabaseRepository {
	wire.Build(NewDatabaseMongoDB, NewDatabasePostgresSQL, NewDatabaseRepository)
	return nil
}

// INFO: Injector Provider Set
var fooSet = wire.NewSet(NewFooRepository, NewFooService)
var barSet = wire.NewSet(NewBarRepository, NewBarService)

func InitializedFooBarService() *FooBarService {
	wire.Build(fooSet, barSet, NewFooBarService)
	return nil
}

// INFO: Injector Binding Interface
// INFO: Injector Salah
//func InitializeHelloService() *HelloService {
//	//INFO: karena NewHelloService butuh SayHello maka NewSayHelloImpl tidak bisa, walaupun NewSayHelloImpl merupakan turunnan dari interface SayHello
//	//INFO: NewHelloService membutuhkan SayHello, sedangkan NewSayHelloImpl kembalinanya merupakan SayHelloImpl
//	wire.Build(NewHelloService, NewSayHelloImpl)
//	return nil
//}

// INFO: Injector Benar
var HelloSet = wire.NewSet(
	NewSayHelloImpl,
	//INFO: jadi jika ada provider yang butuh SayHello maka gunakan SayHelloImpl
	wire.Bind(new(SayHello), new(*SayHelloImpl)),
)

func InitializedHelloService() *HelloService {
	//INFO: provider NewHelloService butuh SayHello
	wire.Build(NewHelloService, HelloSet)
	return nil
}

// INFO: Injector Struct Provider
var FooBarSet = wire.NewSet(
	NewFoo,
	NewBar,
)

func InitializedFooBar() *FooBar {
	wire.Build(
		FooBarSet,
		wire.Struct(new(FooBar), "Foo", "Bar"), // * for all fields
	)
	return nil
}

// INFO: Injcetor Binding Value
func InitializedFooBarUsingValue() *FooBar {
	wire.Build(
		wire.Value(&Foo{}),
		wire.Value(&Bar{}),
		wire.Struct(new(FooBar), "*"),
	)
	return nil
}

// INFO: Injector Interface Value
//func InitializedReader() io.Reader {
//	wire.Build(wire.InterfaceValue(new(io.Reader()), os.Stdin))
//	return nil
//}

// INFO: Injector Struct Filed Provider
func InitializedConfiguration() *Configuration {
	wire.Build(
		NewApplication,
		//INFO: membaut sebuah provider dari sebuah field
		//INFO: karena NewApplication balikannya pointer, kita gunakan new(*Application)
		wire.FieldsOf(new(*Application), "Configuration"),
	)
	return nil
}

// INFO: Injector Cleanup Function
func InitializedConnection(name string) (*Connection, func()) {
	wire.Build(NewConnection, NewFile)
	return nil, nil
}
