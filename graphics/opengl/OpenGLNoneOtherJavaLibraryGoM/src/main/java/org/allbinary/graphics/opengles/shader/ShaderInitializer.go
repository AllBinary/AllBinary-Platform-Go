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

type ShaderInitializer struct {
javaDesktopSelf any

    CommonStrings *CommonStrings
}

// The Java class ShaderInitializer has subclasses so its variables are this interface
type IShaderInitializer interface {
    ShaderInitializer_() *ShaderInitializer
    Init(gl GL10, shader []*Shader, attributeArray []string) int
}

func (this *ShaderInitializer) ShaderInitializer_() *ShaderInitializer {
    return this
}

var ShaderInitializer_Instance IShaderInitializer 

func (this *ShaderInitializer) initFields() {
    this.CommonStrings = CommonStrings_GetInstance()
}

func NewShaderInitializer() *ShaderInitializer {
javaObject := new(ShaderInitializer)
 return JavaInit_NewShaderInitializer(javaObject, javaObject) }
func JavaInit_NewShaderInitializer(this *ShaderInitializer, javaSelf any) *ShaderInitializer {
this.javaDesktopSelf = javaSelf

ShaderInitializer_EnsureInitialized()

    
    this.initFields()
    return this
}


func ShaderInitializer_GetInstance() IShaderInitializer {
ShaderInitializer_EnsureInitialized()

        return (*ShaderInitializer_Instance_Access())
}


func (this *ShaderInitializer) Init(gl GL10, shader []*Shader, attributeArray []string) int {
gl = JavaDesktopDynamic(gl)

        return -1
}


var ShaderInitializer_classInit JavaClassInit
func ShaderInitializer_EnsureInitialized() {
ShaderInitializer_classInit.Ensure(func() {
ShaderInitializer_Instance = NewShaderInitializer()
})
}
func ShaderInitializer_Instance_Access() *IShaderInitializer { ShaderInitializer_EnsureInitialized(); return &ShaderInitializer_Instance }

func (this *ShaderInitializer) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ShaderInitializer) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
