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

type ShaderManagerFactory struct {
}

var ShaderManagerFactory_Instance *ShaderManagerFactory 

func NewShaderManagerFactory() *ShaderManagerFactory {
javaObject := new(ShaderManagerFactory)
 return JavaInit_NewShaderManagerFactory(javaObject, javaObject) }
func JavaInit_NewShaderManagerFactory(this *ShaderManagerFactory, javaSelf any) *ShaderManagerFactory {
ShaderManagerFactory_EnsureInitialized()

    
    return this
}


func ShaderManagerFactory_GetInstance() *ShaderManagerFactory {
ShaderManagerFactory_EnsureInitialized()

        return (*ShaderManagerFactory_Instance_Access())
}


func (this *ShaderManagerFactory) Create() IShaderManager {
        return ShaderManager_GetInstance()
}


var ShaderManagerFactory_classInit JavaClassInit
func ShaderManagerFactory_EnsureInitialized() {
ShaderManagerFactory_classInit.Ensure(func() {
ShaderManagerFactory_Instance = NewShaderManagerFactory()
})
}
func ShaderManagerFactory_Instance_Access() **ShaderManagerFactory { ShaderManagerFactory_EnsureInitialized(); return &ShaderManagerFactory_Instance }
