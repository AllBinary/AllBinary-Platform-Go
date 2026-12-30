/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type OpenGLESImageProcessor struct {
javaDesktopSelf any

}

// The Java class OpenGLESImageProcessor has subclasses so its variables are this interface
type IOpenGLESImageProcessor interface {
    OpenGLESImageProcessor_() *OpenGLESImageProcessor
    Translate(gl GL10, translateX float32, translateY float32)
    Rotate(gl GL10, angle float32)
    Scale(gl GL10, scaleX float32, scaleY float32)
    ColorMask(gl GL10, red float32, green float32, blue float32, alpha float32)
}

func (this *OpenGLESImageProcessor) OpenGLESImageProcessor_() *OpenGLESImageProcessor {
    return this
}

var OpenGLESImageProcessor_Instance IOpenGLESImageProcessor 

func NewOpenGLESImageProcessor() *OpenGLESImageProcessor {
javaObject := new(OpenGLESImageProcessor)
 return JavaInit_NewOpenGLESImageProcessor(javaObject, javaObject) }
func JavaInit_NewOpenGLESImageProcessor(this *OpenGLESImageProcessor, javaSelf any) *OpenGLESImageProcessor {
this.javaDesktopSelf = javaSelf

OpenGLESImageProcessor_EnsureInitialized()

    
    return this
}


func OpenGLESImageProcessor_GetInstance() IOpenGLESImageProcessor {
OpenGLESImageProcessor_EnsureInitialized()

        return (*OpenGLESImageProcessor_Instance_Access())
}


func (this *OpenGLESImageProcessor) Translate(gl GL10, translateX float32, translateY float32) {
gl = JavaDesktopDynamic(gl)

}


func (this *OpenGLESImageProcessor) Rotate(gl GL10, angle float32) {
gl = JavaDesktopDynamic(gl)

}


func (this *OpenGLESImageProcessor) Scale(gl GL10, scaleX float32, scaleY float32) {
gl = JavaDesktopDynamic(gl)

}


func (this *OpenGLESImageProcessor) ColorMask(gl GL10, red float32, green float32, blue float32, alpha float32) {
gl = JavaDesktopDynamic(gl)

}


var OpenGLESImageProcessor_classInit JavaClassInit
func OpenGLESImageProcessor_EnsureInitialized() {
OpenGLESImageProcessor_classInit.Ensure(func() {
OpenGLESImageProcessor_Instance = NewOpenGLESImageProcessor()
})
}
func OpenGLESImageProcessor_Instance_Access() *IOpenGLESImageProcessor { OpenGLESImageProcessor_EnsureInitialized(); return &OpenGLESImageProcessor_Instance }

func (this *OpenGLESImageProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *OpenGLESImageProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
