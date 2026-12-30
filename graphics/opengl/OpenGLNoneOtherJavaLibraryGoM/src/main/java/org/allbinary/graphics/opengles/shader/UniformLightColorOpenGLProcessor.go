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

type UniformLightColorOpenGLProcessor struct {
    OpenGLObject3dProcessor
}



func NewUniformLightColorOpenGLProcessor(shaderComposite IShaderComposite, handleIndex int) *UniformLightColorOpenGLProcessor {
shaderComposite = JavaDesktopDynamic(shaderComposite)

javaObject := new(UniformLightColorOpenGLProcessor)
 return JavaInit_NewUniformLightColorOpenGLProcessor(javaObject, javaObject, shaderComposite, handleIndex) }
func JavaInit_NewUniformLightColorOpenGLProcessor(this *UniformLightColorOpenGLProcessor, javaSelf any, shaderComposite IShaderComposite, handleIndex int) *UniformLightColorOpenGLProcessor {
shaderComposite = JavaDesktopDynamic(shaderComposite)

    
    JavaInit_NewOpenGLObject3dProcessor(&this.OpenGLObject3dProcessor, javaSelf)
    return this
}


func (this *UniformLightColorOpenGLProcessor) Process_1(gl GL10, unused any) {
gl = JavaDesktopDynamic(gl)

}

// Java overloads of UniformLightColorOpenGLProcessor.process
func (this *UniformLightColorOpenGLProcessor) Process(args ...any) {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 2 && Java_IsArg[GL10](args[0], pass) && Java_IsArg[any](args[1], pass) {
            this.Process_1(Java_Arg[GL10](args[0]), Java_Arg[any](args[1]))
            return
        }
    }
    this.OpenGLObject3dProcessor.Process(args...)
}

