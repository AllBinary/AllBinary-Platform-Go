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

type ScreenCaptureNoneFactory struct {
}

var ScreenCaptureNoneFactory_Instance IScreenCapture 

func NewScreenCaptureNoneFactory() *ScreenCaptureNoneFactory {
javaObject := new(ScreenCaptureNoneFactory)
 return JavaInit_NewScreenCaptureNoneFactory(javaObject, javaObject) }
func JavaInit_NewScreenCaptureNoneFactory(this *ScreenCaptureNoneFactory, javaSelf any) *ScreenCaptureNoneFactory {
ScreenCaptureNoneFactory_EnsureInitialized()

    
    return this
}


func ScreenCaptureNoneFactory_GetInstance() IScreenCapture {
ScreenCaptureNoneFactory_EnsureInitialized()

        return (*ScreenCaptureNoneFactory_Instance_Access())
}


var ScreenCaptureNoneFactory_classInit JavaClassInit
func ScreenCaptureNoneFactory_EnsureInitialized() {
ScreenCaptureNoneFactory_classInit.Ensure(func() {
ScreenCaptureNoneFactory_Instance = NewScreenCapture()
})
}
func ScreenCaptureNoneFactory_Instance_Access() *IScreenCapture { ScreenCaptureNoneFactory_EnsureInitialized(); return &ScreenCaptureNoneFactory_Instance }
