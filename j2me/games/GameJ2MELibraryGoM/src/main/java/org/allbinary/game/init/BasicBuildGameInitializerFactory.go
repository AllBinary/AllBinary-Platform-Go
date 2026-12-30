/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type BasicBuildGameInitializerFactory struct {
javaDesktopSelf any

}

// Implements GameInitializationInterfaceFactoryInterface

// The Java class BasicBuildGameInitializerFactory has subclasses so its variables are this interface
type IBasicBuildGameInitializerFactory interface {
    BasicBuildGameInitializerFactory_() *BasicBuildGameInitializerFactory
    GetInstance() GameInitializationInterface
}

func (this *BasicBuildGameInitializerFactory) BasicBuildGameInitializerFactory_() *BasicBuildGameInitializerFactory {
    return this
}

var BasicBuildGameInitializerFactory_NULL_BASE_BUILD_GMAE_INITIALIZER_FACTORY IBasicBuildGameInitializerFactory 

func NewBasicBuildGameInitializerFactory() *BasicBuildGameInitializerFactory {
javaObject := new(BasicBuildGameInitializerFactory)
 return JavaInit_NewBasicBuildGameInitializerFactory(javaObject, javaObject) }
func JavaInit_NewBasicBuildGameInitializerFactory(this *BasicBuildGameInitializerFactory, javaSelf any) *BasicBuildGameInitializerFactory {
this.javaDesktopSelf = javaSelf

BasicBuildGameInitializerFactory_EnsureInitialized()

    
    return this
}


func (this *BasicBuildGameInitializerFactory) GetInstance() GameInitializationInterface {
        return (*BaseGameInitialization_NULL_BASE_GAME_INITIALIZATION_Access())
}

var BasicBuildGameInitializerFactory_classInit JavaClassInit
func BasicBuildGameInitializerFactory_EnsureInitialized() {
BasicBuildGameInitializerFactory_classInit.Ensure(func() {
BasicBuildGameInitializerFactory_NULL_BASE_BUILD_GMAE_INITIALIZER_FACTORY = NewBasicBuildGameInitializerFactory()
})
}
func BasicBuildGameInitializerFactory_NULL_BASE_BUILD_GMAE_INITIALIZER_FACTORY_Access() *IBasicBuildGameInitializerFactory { BasicBuildGameInitializerFactory_EnsureInitialized(); return &BasicBuildGameInitializerFactory_NULL_BASE_BUILD_GMAE_INITIALIZER_FACTORY }

func (this *BasicBuildGameInitializerFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *BasicBuildGameInitializerFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
