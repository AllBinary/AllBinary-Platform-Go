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

type OpenGLESImageTranslate struct {
javaDesktopSelf any

}

// The Java class OpenGLESImageTranslate has subclasses so its variables are this interface
type IOpenGLESImageTranslate interface {
    OpenGLESImageTranslate_() *OpenGLESImageTranslate
    Translate(gl GL10, openGLESImage IOpenGLESImage, x float32, y float32)
    Translate2(gl GL10, openGLESImage IOpenGLESImage)
}

func (this *OpenGLESImageTranslate) OpenGLESImageTranslate_() *OpenGLESImageTranslate {
    return this
}

var OpenGLESImageTranslate_Instance IOpenGLESImageTranslate 

func NewOpenGLESImageTranslate() *OpenGLESImageTranslate {
javaObject := new(OpenGLESImageTranslate)
 return JavaInit_NewOpenGLESImageTranslate(javaObject, javaObject) }
func JavaInit_NewOpenGLESImageTranslate(this *OpenGLESImageTranslate, javaSelf any) *OpenGLESImageTranslate {
this.javaDesktopSelf = javaSelf

OpenGLESImageTranslate_EnsureInitialized()

    
    return this
}


func OpenGLESImageTranslate_GetInstance() IOpenGLESImageTranslate {
OpenGLESImageTranslate_EnsureInitialized()

        return (*OpenGLESImageTranslate_Instance_Access())
}


func (this *OpenGLESImageTranslate) Translate(gl GL10, openGLESImage IOpenGLESImage, x float32, y float32) {
gl = JavaDesktopDynamic(gl)

openGLESImage = JavaDesktopDynamic(openGLESImage)

        openGLESImage.OpenGLESImage_().ImageProcessor.Translate(gl, x, y)
}


func (this *OpenGLESImageTranslate) Translate2(gl GL10, openGLESImage IOpenGLESImage) {
gl = JavaDesktopDynamic(gl)

openGLESImage = JavaDesktopDynamic(openGLESImage)

}


var OpenGLESImageTranslate_classInit JavaClassInit
func OpenGLESImageTranslate_EnsureInitialized() {
OpenGLESImageTranslate_classInit.Ensure(func() {
OpenGLESImageTranslate_Instance = NewOpenGLESImageTranslate()
})
}
func OpenGLESImageTranslate_Instance_Access() *IOpenGLESImageTranslate { OpenGLESImageTranslate_EnsureInitialized(); return &OpenGLESImageTranslate_Instance }

func (this *OpenGLESImageTranslate) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *OpenGLESImageTranslate) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
