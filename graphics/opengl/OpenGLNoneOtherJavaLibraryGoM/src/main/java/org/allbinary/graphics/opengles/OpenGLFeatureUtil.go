/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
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

type OpenGLFeatureUtil struct {
}

var OpenGLFeatureUtil_Instance *OpenGLFeatureUtil 


func OpenGLFeatureUtil_GetInstance() *OpenGLFeatureUtil {
OpenGLFeatureUtil_EnsureInitialized()

        return (*OpenGLFeatureUtil_Instance_Access())
}


func NewOpenGLFeatureUtil() *OpenGLFeatureUtil {
javaObject := new(OpenGLFeatureUtil)
 return JavaInit_NewOpenGLFeatureUtil(javaObject, javaObject) }
func JavaInit_NewOpenGLFeatureUtil(this *OpenGLFeatureUtil, javaSelf any) *OpenGLFeatureUtil {
OpenGLFeatureUtil_EnsureInitialized()

    
    return this
}


func (this *OpenGLFeatureUtil) IsAnyThreed() bool {
        return false
}


var OpenGLFeatureUtil_classInit JavaClassInit
func OpenGLFeatureUtil_EnsureInitialized() {
OpenGLFeatureUtil_classInit.Ensure(func() {
OpenGLFeatureUtil_Instance = NewOpenGLFeatureUtil()
})
}
func OpenGLFeatureUtil_Instance_Access() **OpenGLFeatureUtil { OpenGLFeatureUtil_EnsureInitialized(); return &OpenGLFeatureUtil_Instance }
