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

type WebappClassLoaderInfo struct {
}

var WebappClassLoaderInfo_ClassLoader any 


func NewWebappClassLoaderInfo() *WebappClassLoaderInfo {
javaObject := new(WebappClassLoaderInfo)
 return JavaInit_NewWebappClassLoaderInfo(javaObject, javaObject) }
func JavaInit_NewWebappClassLoaderInfo(this *WebappClassLoaderInfo, javaSelf any) *WebappClassLoaderInfo {
WebappClassLoaderInfo_EnsureInitialized()

    
    return this
}


// synchronized
func WebappClassLoaderInfo_SetLoader(classLoader *ClassLoader) {
WebappClassLoaderInfo_EnsureInitialized()

        (*WebappClassLoaderInfo_ClassLoader_Access()) = classLoader
}


// synchronized
func WebappClassLoaderInfo_GetLoader() *ClassLoader {
WebappClassLoaderInfo_EnsureInitialized()

        return func() *ClassLoader { value := any((*WebappClassLoaderInfo_ClassLoader_Access())); if value == nil { var zero *ClassLoader; return zero }; return value.(*ClassLoader) }()
}


var WebappClassLoaderInfo_classInit JavaClassInit
func WebappClassLoaderInfo_EnsureInitialized() {
WebappClassLoaderInfo_classInit.Ensure(func() {
WebappClassLoaderInfo_ClassLoader = NullUtil_GetInstance().NULL_OBJECT
})
}
func WebappClassLoaderInfo_ClassLoader_Access() *any { WebappClassLoaderInfo_EnsureInitialized(); return &WebappClassLoaderInfo_ClassLoader }
