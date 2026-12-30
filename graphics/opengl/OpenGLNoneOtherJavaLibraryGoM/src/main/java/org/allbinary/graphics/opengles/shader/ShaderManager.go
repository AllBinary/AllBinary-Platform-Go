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

type ShaderManager struct {
    LOAD_SHADER string
    CommonStrings *CommonStrings
    GL_VERTEX_SHADER int
    GL_FRAGMENT_SHADER int
}

// The Java class ShaderManager has subclasses so its variables are this interface
type IShaderManager interface {
    ShaderManager_() *ShaderManager
    Load(gl GL10, resource string, shaderAsStringArray []string, shaderType int) int
    LoadShader(gl GL10, resource string, stringList IBasicArrayList, shaderType int) int
}

func (this *ShaderManager) ShaderManager_() *ShaderManager {
    return this
}

var ShaderManager_Instance IShaderManager 

func (this *ShaderManager) initFields() {
    this.LOAD_SHADER = "loadShader"
    this.CommonStrings = CommonStrings_GetInstance()
    
    
}


func ShaderManager_GetInstance() IShaderManager {
ShaderManager_EnsureInitialized()

        return (*ShaderManager_Instance_Access())
}


func NewShaderManager(GL_VERTEX_SHADER int, GL_FRAGMENT_SHADER int) *ShaderManager {
javaObject := new(ShaderManager)
 return JavaInit_NewShaderManager(javaObject, javaObject, GL_VERTEX_SHADER, GL_FRAGMENT_SHADER) }
func JavaInit_NewShaderManager(this *ShaderManager, javaSelf any, GL_VERTEX_SHADER int, GL_FRAGMENT_SHADER int) *ShaderManager {
ShaderManager_EnsureInitialized()

    
    this.initFields()
        this.GL_VERTEX_SHADER = GL_VERTEX_SHADER
        this.GL_FRAGMENT_SHADER = GL_FRAGMENT_SHADER
    return this
}


func (this *ShaderManager) Load(gl GL10, resource string, shaderAsStringArray []string, shaderType int) int {
gl = JavaDesktopDynamic(gl)

        return -1
}


func (this *ShaderManager) LoadShader(gl GL10, resource string, stringList IBasicArrayList, shaderType int) int {
gl = JavaDesktopDynamic(gl)

stringList = JavaDesktopDynamic(stringList)

        return -1
}


var ShaderManager_classInit JavaClassInit
func ShaderManager_EnsureInitialized() {
ShaderManager_classInit.Ensure(func() {
ShaderManager_Instance = NewShaderManager(-1, -1)
})
}
func ShaderManager_Instance_Access() *IShaderManager { ShaderManager_EnsureInitialized(); return &ShaderManager_Instance }
