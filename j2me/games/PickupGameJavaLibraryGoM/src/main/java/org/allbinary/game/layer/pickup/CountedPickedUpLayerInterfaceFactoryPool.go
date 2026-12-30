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

type CountedPickedUpLayerInterfaceFactoryPool struct {
    List IBasicArrayList
}

var CountedPickedUpLayerInterfaceFactoryPool_SINGLETON *CountedPickedUpLayerInterfaceFactoryPool 

func (this *CountedPickedUpLayerInterfaceFactoryPool) initFields() {
    
}


func NewCountedPickedUpLayerInterfaceFactoryPool() *CountedPickedUpLayerInterfaceFactoryPool {
javaObject := new(CountedPickedUpLayerInterfaceFactoryPool)
 return JavaInit_NewCountedPickedUpLayerInterfaceFactoryPool(javaObject, javaObject) }
func JavaInit_NewCountedPickedUpLayerInterfaceFactoryPool(this *CountedPickedUpLayerInterfaceFactoryPool, javaSelf any) *CountedPickedUpLayerInterfaceFactoryPool {
CountedPickedUpLayerInterfaceFactoryPool_EnsureInitialized()

    
    this.initFields()
        this.List = NewBasicArrayListD()
    return this
}


func (this *CountedPickedUpLayerInterfaceFactoryPool) GetList() IBasicArrayList {
        return this.List
}


func CountedPickedUpLayerInterfaceFactoryPool_GetInstance() *CountedPickedUpLayerInterfaceFactoryPool {
CountedPickedUpLayerInterfaceFactoryPool_EnsureInitialized()

        return (*CountedPickedUpLayerInterfaceFactoryPool_SINGLETON_Access())
}


func CountedPickedUpLayerInterfaceFactoryPool_Init() {
CountedPickedUpLayerInterfaceFactoryPool_EnsureInitialized()

        (*CountedPickedUpLayerInterfaceFactoryPool_SINGLETON_Access()) = NewCountedPickedUpLayerInterfaceFactoryPool()
}

var CountedPickedUpLayerInterfaceFactoryPool_classInit JavaClassInit
func CountedPickedUpLayerInterfaceFactoryPool_EnsureInitialized() {
CountedPickedUpLayerInterfaceFactoryPool_classInit.Ensure(func() {
CountedPickedUpLayerInterfaceFactoryPool_SINGLETON = NewCountedPickedUpLayerInterfaceFactoryPool()
})
}
func CountedPickedUpLayerInterfaceFactoryPool_SINGLETON_Access() **CountedPickedUpLayerInterfaceFactoryPool { CountedPickedUpLayerInterfaceFactoryPool_EnsureInitialized(); return &CountedPickedUpLayerInterfaceFactoryPool_SINGLETON }
