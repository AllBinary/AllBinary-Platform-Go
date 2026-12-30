/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type SimpleShaderInitializer struct {
    ShaderInitializer
}

var SimpleShaderInitializer_InstanceC *SimpleShaderInitializer 

func NewSimpleShaderInitializer() *SimpleShaderInitializer {
javaObject := new(SimpleShaderInitializer)
 return JavaInit_NewSimpleShaderInitializer(javaObject, javaObject) }
func JavaInit_NewSimpleShaderInitializer(this *SimpleShaderInitializer, javaSelf any) *SimpleShaderInitializer {
SimpleShaderInitializer_EnsureInitialized()

    
    JavaInit_NewShaderInitializer(&this.ShaderInitializer, javaSelf)
    return this
}


func SimpleShaderInitializer_GetInstance() *SimpleShaderInitializer {
SimpleShaderInitializer_EnsureInitialized()

        return (*SimpleShaderInitializer_InstanceC_Access())
}


var SimpleShaderInitializer_classInit JavaClassInit
func SimpleShaderInitializer_EnsureInitialized() {
SimpleShaderInitializer_classInit.Ensure(func() {
SimpleShaderInitializer_InstanceC = NewSimpleShaderInitializer()
})
}
func SimpleShaderInitializer_InstanceC_Access() **SimpleShaderInitializer { SimpleShaderInitializer_EnsureInitialized(); return &SimpleShaderInitializer_InstanceC }
