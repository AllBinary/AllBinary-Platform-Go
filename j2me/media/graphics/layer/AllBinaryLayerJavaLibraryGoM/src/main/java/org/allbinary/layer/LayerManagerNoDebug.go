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

type LayerManagerNoDebug struct {
    LayerManagerLoggingBase
}

var LayerManagerNoDebug_Instance *LayerManagerNoDebug 

func NewLayerManagerNoDebug() *LayerManagerNoDebug {
javaObject := new(LayerManagerNoDebug)
 return JavaInit_NewLayerManagerNoDebug(javaObject, javaObject) }
func JavaInit_NewLayerManagerNoDebug(this *LayerManagerNoDebug, javaSelf any) *LayerManagerNoDebug {
LayerManagerNoDebug_EnsureInitialized()

    
    JavaInit_NewLayerManagerLoggingBase(&this.LayerManagerLoggingBase, javaSelf)
    return this
}


func LayerManagerNoDebug_GetInstance() *LayerManagerNoDebug {
LayerManagerNoDebug_EnsureInitialized()

        return (*LayerManagerNoDebug_Instance_Access())
}


var LayerManagerNoDebug_classInit JavaClassInit
func LayerManagerNoDebug_EnsureInitialized() {
LayerManagerNoDebug_classInit.Ensure(func() {
LayerManagerNoDebug_Instance = NewLayerManagerNoDebug()
})
}
func LayerManagerNoDebug_Instance_Access() **LayerManagerNoDebug { LayerManagerNoDebug_EnsureInitialized(); return &LayerManagerNoDebug_Instance }
