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

type SWTRunnableProcessor struct {
    SWTProcessor
}

var SWTRunnableProcessor_InstanceR *SWTRunnableProcessor 


func SWTRunnableProcessor_GetInstance() *SWTRunnableProcessor {
SWTRunnableProcessor_EnsureInitialized()

        return (*SWTRunnableProcessor_InstanceR_Access())
}


func NewSWTRunnableProcessor() *SWTRunnableProcessor {
javaObject := new(SWTRunnableProcessor)
 return JavaInit_NewSWTRunnableProcessor(javaObject, javaObject) }
func JavaInit_NewSWTRunnableProcessor(this *SWTRunnableProcessor, javaSelf any) *SWTRunnableProcessor {
SWTRunnableProcessor_EnsureInitialized()

    
    JavaInit_NewSWTProcessor(&this.SWTProcessor, javaSelf)
    return this
}


func (this *SWTRunnableProcessor) Process(display *EclipseDisplay) {
        this.Runnable.Run()
}


var SWTRunnableProcessor_classInit JavaClassInit
func SWTRunnableProcessor_EnsureInitialized() {
SWTRunnableProcessor_classInit.Ensure(func() {
SWTRunnableProcessor_InstanceR = NewSWTRunnableProcessor()
})
}
func SWTRunnableProcessor_InstanceR_Access() **SWTRunnableProcessor { SWTRunnableProcessor_EnsureInitialized(); return &SWTRunnableProcessor_InstanceR }
