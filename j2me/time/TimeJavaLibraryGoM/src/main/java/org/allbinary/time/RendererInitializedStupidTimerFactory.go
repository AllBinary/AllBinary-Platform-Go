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

type RendererInitializedStupidTimerFactory struct {
}

var RendererInitializedStupidTimerFactory_Instance *StupidTimer 

func NewRendererInitializedStupidTimerFactory() *RendererInitializedStupidTimerFactory {
javaObject := new(RendererInitializedStupidTimerFactory)
 return JavaInit_NewRendererInitializedStupidTimerFactory(javaObject, javaObject) }
func JavaInit_NewRendererInitializedStupidTimerFactory(this *RendererInitializedStupidTimerFactory, javaSelf any) *RendererInitializedStupidTimerFactory {
RendererInitializedStupidTimerFactory_EnsureInitialized()

    
    return this
}


func RendererInitializedStupidTimerFactory_GetInstance() *StupidTimer {
RendererInitializedStupidTimerFactory_EnsureInitialized()

        return (*RendererInitializedStupidTimerFactory_Instance_Access())
}


var RendererInitializedStupidTimerFactory_classInit JavaClassInit
func RendererInitializedStupidTimerFactory_EnsureInitialized() {
RendererInitializedStupidTimerFactory_classInit.Ensure(func() {
RendererInitializedStupidTimerFactory_Instance = NewStupidTimer()
})
}
func RendererInitializedStupidTimerFactory_Instance_Access() **StupidTimer { RendererInitializedStupidTimerFactory_EnsureInitialized(); return &RendererInitializedStupidTimerFactory_Instance }
