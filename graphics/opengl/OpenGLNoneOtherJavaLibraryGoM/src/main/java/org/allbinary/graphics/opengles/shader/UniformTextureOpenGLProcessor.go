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

type UniformTextureOpenGLProcessor struct {
    OpenGLObject3dProcessor
}



func NewUniformTextureOpenGLProcessor(shaderComposite IShaderComposite, handleIndex int) *UniformTextureOpenGLProcessor {
shaderComposite = JavaDesktopDynamic(shaderComposite)

javaObject := new(UniformTextureOpenGLProcessor)
 return JavaInit_NewUniformTextureOpenGLProcessor(javaObject, javaObject, shaderComposite, handleIndex) }
func JavaInit_NewUniformTextureOpenGLProcessor(this *UniformTextureOpenGLProcessor, javaSelf any, shaderComposite IShaderComposite, handleIndex int) *UniformTextureOpenGLProcessor {
shaderComposite = JavaDesktopDynamic(shaderComposite)

    
    JavaInit_NewOpenGLObject3dProcessor(&this.OpenGLObject3dProcessor, javaSelf)
    return this
}


func (this *UniformTextureOpenGLProcessor) Process_1(gl GL10, unused any, index int) {
gl = JavaDesktopDynamic(gl)

}

// Java overloads of UniformTextureOpenGLProcessor.process
func (this *UniformTextureOpenGLProcessor) Process(args ...any) {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 3 && Java_IsArg[GL10](args[0], pass) && Java_IsArg[any](args[1], pass) && Java_IsArg[int](args[2], pass) {
            this.Process_1(Java_Arg[GL10](args[0]), Java_Arg[any](args[1]), Java_Arg[int](args[2]))
            return
        }
    }
    this.OpenGLObject3dProcessor.Process(args...)
}

