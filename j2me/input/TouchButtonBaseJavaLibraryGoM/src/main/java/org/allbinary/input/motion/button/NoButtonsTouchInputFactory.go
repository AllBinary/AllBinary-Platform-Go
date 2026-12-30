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

type NoButtonsTouchInputFactory struct {
}

var NoButtonsTouchInputFactory_Instance IBaseTouchInput 

func NewNoButtonsTouchInputFactory() *NoButtonsTouchInputFactory {
javaObject := new(NoButtonsTouchInputFactory)
 return JavaInit_NewNoButtonsTouchInputFactory(javaObject, javaObject) }
func JavaInit_NewNoButtonsTouchInputFactory(this *NoButtonsTouchInputFactory, javaSelf any) *NoButtonsTouchInputFactory {
NoButtonsTouchInputFactory_EnsureInitialized()

    
    return this
}


func NoButtonsTouchInputFactory_GetInstance() IBaseTouchInput {
NoButtonsTouchInputFactory_EnsureInitialized()

        return (*NoButtonsTouchInputFactory_Instance_Access())
}


var NoButtonsTouchInputFactory_classInit JavaClassInit
func NoButtonsTouchInputFactory_EnsureInitialized() {
NoButtonsTouchInputFactory_classInit.Ensure(func() {
NoButtonsTouchInputFactory_Instance = NewBaseTouchInput()
})
}
func NoButtonsTouchInputFactory_Instance_Access() *IBaseTouchInput { NoButtonsTouchInputFactory_EnsureInitialized(); return &NoButtonsTouchInputFactory_Instance }
