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

type ProcessPaintableSingletonFactory struct {
}

var ProcessPaintableSingletonFactory_SINGLETON IProcessPaintable 


func NewProcessPaintableSingletonFactory() *ProcessPaintableSingletonFactory {
javaObject := new(ProcessPaintableSingletonFactory)
 return JavaInit_NewProcessPaintableSingletonFactory(javaObject, javaObject) }
func JavaInit_NewProcessPaintableSingletonFactory(this *ProcessPaintableSingletonFactory, javaSelf any) *ProcessPaintableSingletonFactory {
ProcessPaintableSingletonFactory_EnsureInitialized()

    
    return this
}


func ProcessPaintableSingletonFactory_GetInstance() IProcessPaintable {
ProcessPaintableSingletonFactory_EnsureInitialized()

        return (*ProcessPaintableSingletonFactory_SINGLETON_Access())
}


var ProcessPaintableSingletonFactory_classInit JavaClassInit
func ProcessPaintableSingletonFactory_EnsureInitialized() {
ProcessPaintableSingletonFactory_classInit.Ensure(func() {
ProcessPaintableSingletonFactory_SINGLETON = NewProcessPaintable()
})
}
func ProcessPaintableSingletonFactory_SINGLETON_Access() *IProcessPaintable { ProcessPaintableSingletonFactory_EnsureInitialized(); return &ProcessPaintableSingletonFactory_SINGLETON }
