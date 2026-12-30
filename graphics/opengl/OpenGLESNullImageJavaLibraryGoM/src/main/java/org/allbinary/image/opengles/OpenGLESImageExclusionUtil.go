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

type OpenGLESImageExclusionUtil struct {
    List IBasicArrayList
}

var OpenGLESImageExclusionUtil_Instance *OpenGLESImageExclusionUtil 

func (this *OpenGLESImageExclusionUtil) initFields() {
    this.List = NewBasicArrayListD()
}

func NewOpenGLESImageExclusionUtil() *OpenGLESImageExclusionUtil {
javaObject := new(OpenGLESImageExclusionUtil)
 return JavaInit_NewOpenGLESImageExclusionUtil(javaObject, javaObject) }
func JavaInit_NewOpenGLESImageExclusionUtil(this *OpenGLESImageExclusionUtil, javaSelf any) *OpenGLESImageExclusionUtil {
OpenGLESImageExclusionUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func OpenGLESImageExclusionUtil_GetInstance() *OpenGLESImageExclusionUtil {
OpenGLESImageExclusionUtil_EnsureInitialized()

        return (*OpenGLESImageExclusionUtil_Instance_Access())
}


func (this *OpenGLESImageExclusionUtil) IsCustomScaling(image IImage) bool {
image = JavaDesktopDynamic(image)

        return false
}


var OpenGLESImageExclusionUtil_classInit JavaClassInit
func OpenGLESImageExclusionUtil_EnsureInitialized() {
OpenGLESImageExclusionUtil_classInit.Ensure(func() {
OpenGLESImageExclusionUtil_Instance = NewOpenGLESImageExclusionUtil()
})
}
func OpenGLESImageExclusionUtil_Instance_Access() **OpenGLESImageExclusionUtil { OpenGLESImageExclusionUtil_EnsureInitialized(); return &OpenGLESImageExclusionUtil_Instance }
