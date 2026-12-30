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

package ag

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

type ThrustAIVisitorFactory struct {
}

var ThrustAIVisitorFactory_Instance *ThrustAIVisitor 

func NewThrustAIVisitorFactory() *ThrustAIVisitorFactory {
javaObject := new(ThrustAIVisitorFactory)
 return JavaInit_NewThrustAIVisitorFactory(javaObject, javaObject) }
func JavaInit_NewThrustAIVisitorFactory(this *ThrustAIVisitorFactory, javaSelf any) *ThrustAIVisitorFactory {
ThrustAIVisitorFactory_EnsureInitialized()

    
    return this
}


func ThrustAIVisitorFactory_GetInstance() *ThrustAIVisitor {
ThrustAIVisitorFactory_EnsureInitialized()

        return (*ThrustAIVisitorFactory_Instance_Access())
}

var ThrustAIVisitorFactory_classInit JavaClassInit
func ThrustAIVisitorFactory_EnsureInitialized() {
ThrustAIVisitorFactory_classInit.Ensure(func() {
ThrustAIVisitorFactory_Instance = NewThrustAIVisitor()
})
}
func ThrustAIVisitorFactory_Instance_Access() **ThrustAIVisitor { ThrustAIVisitorFactory_EnsureInitialized(); return &ThrustAIVisitorFactory_Instance }
