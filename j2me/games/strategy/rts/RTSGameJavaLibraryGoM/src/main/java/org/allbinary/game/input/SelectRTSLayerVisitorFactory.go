/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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

package ag
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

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
    . "org/allbinary"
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
var _ = Java_Equals

type SelectRTSLayerVisitorFactory struct {
}

// Implements SelectRTSLayerVisitorFactoryInterface

var SelectRTSLayerVisitorFactory_Instance *SelectRTSLayerVisitorFactory 


func SelectRTSLayerVisitorFactory_GetInstance() *SelectRTSLayerVisitorFactory {
SelectRTSLayerVisitorFactory_EnsureInitialized()

        return (*SelectRTSLayerVisitorFactory_Instance_Access())
}


func NewSelectRTSLayerVisitorFactory() *SelectRTSLayerVisitorFactory {
javaObject := new(SelectRTSLayerVisitorFactory)
 return JavaInit_NewSelectRTSLayerVisitorFactory(javaObject, javaObject) }
func JavaInit_NewSelectRTSLayerVisitorFactory(this *SelectRTSLayerVisitorFactory, javaSelf any) *SelectRTSLayerVisitorFactory {
SelectRTSLayerVisitorFactory_EnsureInitialized()

    
    return this
}


func (this *SelectRTSLayerVisitorFactory) Create(selectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput) IVisitor {
        return NewSelectRTSLayerVisitor()
}

var SelectRTSLayerVisitorFactory_classInit JavaClassInit
func SelectRTSLayerVisitorFactory_EnsureInitialized() {
SelectRTSLayerVisitorFactory_classInit.Ensure(func() {
SelectRTSLayerVisitorFactory_Instance = NewSelectRTSLayerVisitorFactory()
})
}
func SelectRTSLayerVisitorFactory_Instance_Access() **SelectRTSLayerVisitorFactory { SelectRTSLayerVisitorFactory_EnsureInitialized(); return &SelectRTSLayerVisitorFactory_Instance }
