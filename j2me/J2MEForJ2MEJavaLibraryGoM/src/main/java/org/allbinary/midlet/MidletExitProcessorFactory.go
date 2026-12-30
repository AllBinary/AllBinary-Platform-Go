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

type MidletExitProcessorFactory struct {
}

var MidletExitProcessorFactory_Instance *MidletExitProcessorFactory 

func NewMidletExitProcessorFactory() *MidletExitProcessorFactory {
javaObject := new(MidletExitProcessorFactory)
 return JavaInit_NewMidletExitProcessorFactory(javaObject, javaObject) }
func JavaInit_NewMidletExitProcessorFactory(this *MidletExitProcessorFactory, javaSelf any) *MidletExitProcessorFactory {
MidletExitProcessorFactory_EnsureInitialized()

    
    return this
}


func MidletExitProcessorFactory_GetInstance() *MidletExitProcessorFactory {
MidletExitProcessorFactory_EnsureInitialized()

        return (*MidletExitProcessorFactory_Instance_Access())
}


func (this *MidletExitProcessorFactory) GetExitInstance(midlet IMIDlet) IProcessor {
midlet = JavaDesktopDynamic(midlet)

        if AppletUtil_IsAppletLoader(midlet) || J2MEUtil_IsJ2ME() {
            return Processor_GetInstance()
        } else {
            return NewMidletExitProcessor(midlet)
        }
    panic("unreachable")
}


var MidletExitProcessorFactory_classInit JavaClassInit
func MidletExitProcessorFactory_EnsureInitialized() {
MidletExitProcessorFactory_classInit.Ensure(func() {
MidletExitProcessorFactory_Instance = NewMidletExitProcessorFactory()
})
}
func MidletExitProcessorFactory_Instance_Access() **MidletExitProcessorFactory { MidletExitProcessorFactory_EnsureInitialized(); return &MidletExitProcessorFactory_Instance }
