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

type AllBinaryRenderer struct {
}

var AllBinaryRenderer_Instance *AllBinaryRenderer 

func NewAllBinaryRenderer() *AllBinaryRenderer {
javaObject := new(AllBinaryRenderer)
 return JavaInit_NewAllBinaryRenderer(javaObject, javaObject) }
func JavaInit_NewAllBinaryRenderer(this *AllBinaryRenderer, javaSelf any) *AllBinaryRenderer {
AllBinaryRenderer_EnsureInitialized()

    
    return this
}


func AllBinaryRenderer_GetInstance() *AllBinaryRenderer {
AllBinaryRenderer_EnsureInitialized()

        return (*AllBinaryRenderer_Instance_Access())
}


func (this *AllBinaryRenderer) SetRunnable(runnable Runnable) {
}


func (this *AllBinaryRenderer) ClearRunnable() {
}


var AllBinaryRenderer_classInit JavaClassInit
func AllBinaryRenderer_EnsureInitialized() {
AllBinaryRenderer_classInit.Ensure(func() {
AllBinaryRenderer_Instance = NewAllBinaryRenderer()
})
}
func AllBinaryRenderer_Instance_Access() **AllBinaryRenderer { AllBinaryRenderer_EnsureInitialized(); return &AllBinaryRenderer_Instance }
