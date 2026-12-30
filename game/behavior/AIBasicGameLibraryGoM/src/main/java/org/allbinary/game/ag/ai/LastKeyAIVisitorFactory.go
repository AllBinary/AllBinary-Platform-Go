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

type LastKeyAIVisitorFactory struct {
}

var LastKeyAIVisitorFactory_Instance *LastKeyAIVisitor 

func NewLastKeyAIVisitorFactory() *LastKeyAIVisitorFactory {
javaObject := new(LastKeyAIVisitorFactory)
 return JavaInit_NewLastKeyAIVisitorFactory(javaObject, javaObject) }
func JavaInit_NewLastKeyAIVisitorFactory(this *LastKeyAIVisitorFactory, javaSelf any) *LastKeyAIVisitorFactory {
LastKeyAIVisitorFactory_EnsureInitialized()

    
    return this
}


func LastKeyAIVisitorFactory_GetInstance() *LastKeyAIVisitor {
LastKeyAIVisitorFactory_EnsureInitialized()

        return (*LastKeyAIVisitorFactory_Instance_Access())
}

var LastKeyAIVisitorFactory_classInit JavaClassInit
func LastKeyAIVisitorFactory_EnsureInitialized() {
LastKeyAIVisitorFactory_classInit.Ensure(func() {
LastKeyAIVisitorFactory_Instance = NewLastKeyAIVisitor()
})
}
func LastKeyAIVisitorFactory_Instance_Access() **LastKeyAIVisitor { LastKeyAIVisitorFactory_EnsureInitialized(); return &LastKeyAIVisitorFactory_Instance }
