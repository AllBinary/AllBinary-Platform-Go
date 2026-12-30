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

type NullOpenGLTextureProcessor struct {
}

var NullOpenGLTextureProcessor_Instance IOpenGLObject3dProcessor 

func NewNullOpenGLTextureProcessor() *NullOpenGLTextureProcessor {
javaObject := new(NullOpenGLTextureProcessor)
 return JavaInit_NewNullOpenGLTextureProcessor(javaObject, javaObject) }
func JavaInit_NewNullOpenGLTextureProcessor(this *NullOpenGLTextureProcessor, javaSelf any) *NullOpenGLTextureProcessor {
NullOpenGLTextureProcessor_EnsureInitialized()

    
    return this
}


func NullOpenGLTextureProcessor_GetInstance() IOpenGLObject3dProcessor {
NullOpenGLTextureProcessor_EnsureInitialized()

        return (*NullOpenGLTextureProcessor_Instance_Access())
}


var NullOpenGLTextureProcessor_classInit JavaClassInit
func NullOpenGLTextureProcessor_EnsureInitialized() {
NullOpenGLTextureProcessor_classInit.Ensure(func() {
NullOpenGLTextureProcessor_Instance = NewOpenGLObject3dProcessor()
})
}
func NullOpenGLTextureProcessor_Instance_Access() *IOpenGLObject3dProcessor { NullOpenGLTextureProcessor_EnsureInitialized(); return &NullOpenGLTextureProcessor_Instance }
