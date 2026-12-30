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

type PlatformShaderComposite struct {
    ShaderComposite
}



func NewPlatformShaderComposite(requiresOpenGLVersion string, shaderArray []*Shader, compositeShaderUpdater ICompositeShaderUpdater, shaderInitializer IShaderInitializer, modelViewProjection *ModelViewProjection, colorOpenGLProcessor IOpenGLProcessor, vertexOpenGLProcessor IOpenGLProcessor) *PlatformShaderComposite {
compositeShaderUpdater = JavaDesktopDynamic(compositeShaderUpdater)

shaderInitializer = JavaDesktopDynamic(shaderInitializer)

colorOpenGLProcessor = JavaDesktopDynamic(colorOpenGLProcessor)

vertexOpenGLProcessor = JavaDesktopDynamic(vertexOpenGLProcessor)

javaObject := new(PlatformShaderComposite)
 return JavaInit_NewPlatformShaderComposite(javaObject, javaObject, requiresOpenGLVersion, shaderArray, compositeShaderUpdater, shaderInitializer, modelViewProjection, colorOpenGLProcessor, vertexOpenGLProcessor) }
func JavaInit_NewPlatformShaderComposite(this *PlatformShaderComposite, javaSelf any, requiresOpenGLVersion string, shaderArray []*Shader, compositeShaderUpdater ICompositeShaderUpdater, shaderInitializer IShaderInitializer, modelViewProjection *ModelViewProjection, colorOpenGLProcessor IOpenGLProcessor, vertexOpenGLProcessor IOpenGLProcessor) *PlatformShaderComposite {
compositeShaderUpdater = JavaDesktopDynamic(compositeShaderUpdater)

shaderInitializer = JavaDesktopDynamic(shaderInitializer)

colorOpenGLProcessor = JavaDesktopDynamic(colorOpenGLProcessor)

vertexOpenGLProcessor = JavaDesktopDynamic(vertexOpenGLProcessor)

    
        JavaInit_NewShaderComposite(&this.ShaderComposite, javaSelf, requiresOpenGLVersion, shaderArray, compositeShaderUpdater, shaderInitializer, modelViewProjection, colorOpenGLProcessor, vertexOpenGLProcessor, NullOpenGLProcessorFactory_GetInstance())
    return this
}

