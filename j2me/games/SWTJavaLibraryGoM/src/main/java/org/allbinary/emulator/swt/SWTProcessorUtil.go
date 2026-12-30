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

type SWTProcessorUtil struct {
    SwtProcessor ISWTProcessor
}

var SWTProcessorUtil_Instance *SWTProcessorUtil 

func (this *SWTProcessorUtil) initFields() {
    this.SwtProcessor = SWTProcessor_GetInstance()
}

func NewSWTProcessorUtil() *SWTProcessorUtil {
javaObject := new(SWTProcessorUtil)
 return JavaInit_NewSWTProcessorUtil(javaObject, javaObject) }
func JavaInit_NewSWTProcessorUtil(this *SWTProcessorUtil, javaSelf any) *SWTProcessorUtil {
SWTProcessorUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func SWTProcessorUtil_GetInstance() *SWTProcessorUtil {
SWTProcessorUtil_EnsureInitialized()

        return (*SWTProcessorUtil_Instance_Access())
}


var SWTProcessorUtil_classInit JavaClassInit
func SWTProcessorUtil_EnsureInitialized() {
SWTProcessorUtil_classInit.Ensure(func() {
SWTProcessorUtil_Instance = NewSWTProcessorUtil()
})
}
func SWTProcessorUtil_Instance_Access() **SWTProcessorUtil { SWTProcessorUtil_EnsureInitialized(); return &SWTProcessorUtil_Instance }
