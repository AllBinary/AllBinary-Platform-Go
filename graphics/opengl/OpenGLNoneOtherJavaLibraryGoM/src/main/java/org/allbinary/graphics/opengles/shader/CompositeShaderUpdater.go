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

type CompositeShaderUpdater struct {
javaDesktopSelf any

    ShaderUpdater
    CommonSeps *CommonSeps
}

// The Java class CompositeShaderUpdater has subclasses so its variables are this interface
type ICompositeShaderUpdater interface {
    IShaderUpdater
    CompositeShaderUpdater_() *CompositeShaderUpdater
    OnSurfaceCreated_Java(gl GL10, eglConfig *EGLConfig, programHandle int)
    OnSurfaceDestroyed(gl GL10)
}

func (this *CompositeShaderUpdater) CompositeShaderUpdater_() *CompositeShaderUpdater {
    return this
}

var CompositeShaderUpdater_InstanceC ICompositeShaderUpdater 

func (this *CompositeShaderUpdater) initFields() {
    this.CommonSeps = CommonSeps_GetInstance()
}


func CompositeShaderUpdater_GetInstance() ICompositeShaderUpdater {
CompositeShaderUpdater_EnsureInitialized()

        return (*CompositeShaderUpdater_InstanceC_Access())
}


func NewCompositeShaderUpdater(uniformBlockArray []string, uniformArray []string, attributeArray []string, attributeHandleArray []int) *CompositeShaderUpdater {
javaObject := new(CompositeShaderUpdater)
 return JavaInit_NewCompositeShaderUpdater(javaObject, javaObject, uniformBlockArray, uniformArray, attributeArray, attributeHandleArray) }
func JavaInit_NewCompositeShaderUpdater(this *CompositeShaderUpdater, javaSelf any, uniformBlockArray []string, uniformArray []string, attributeArray []string, attributeHandleArray []int) *CompositeShaderUpdater {
this.javaDesktopSelf = javaSelf

CompositeShaderUpdater_EnsureInitialized()

    
    JavaInit_NewShaderUpdater(&this.ShaderUpdater, javaSelf)
    this.initFields()
    return this
}


func (this *CompositeShaderUpdater) OnSurfaceCreated_Java(gl GL10, eglConfig *EGLConfig, programHandle int) {
gl = JavaDesktopDynamic(gl)

}


func (this *CompositeShaderUpdater) OnSurfaceDestroyed(gl GL10) {
gl = JavaDesktopDynamic(gl)

}


var CompositeShaderUpdater_classInit JavaClassInit
func CompositeShaderUpdater_EnsureInitialized() {
CompositeShaderUpdater_classInit.Ensure(func() {
CompositeShaderUpdater_InstanceC = NewCompositeShaderUpdater(StringUtil_GetInstance().GetArrayInstance(), StringUtil_GetInstance().GetArrayInstance(), StringUtil_GetInstance().GetArrayInstance(), NullUtil_GetInstance().NULL_INT_ARRAY)
})
}
func CompositeShaderUpdater_InstanceC_Access() *ICompositeShaderUpdater { CompositeShaderUpdater_EnsureInitialized(); return &CompositeShaderUpdater_InstanceC }

func (this *CompositeShaderUpdater) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CompositeShaderUpdater) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
