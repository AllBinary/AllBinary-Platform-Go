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

type ScreenRepaintProcessorFactory struct {
}

var ScreenRepaintProcessorFactory_Instance *ScreenRepaintProcessorFactory 


func ScreenRepaintProcessorFactory_GetInstance() *ScreenRepaintProcessorFactory {
ScreenRepaintProcessorFactory_EnsureInitialized()

        return (*ScreenRepaintProcessorFactory_Instance_Access())
}


func NewScreenRepaintProcessorFactory() *ScreenRepaintProcessorFactory {
javaObject := new(ScreenRepaintProcessorFactory)
 return JavaInit_NewScreenRepaintProcessorFactory(javaObject, javaObject) }
func JavaInit_NewScreenRepaintProcessorFactory(this *ScreenRepaintProcessorFactory, javaSelf any) *ScreenRepaintProcessorFactory {
ScreenRepaintProcessorFactory_EnsureInitialized()

    
    return this
}


func (this *ScreenRepaintProcessorFactory) Create(displayable IDisplayable) IProcessor {
displayable = JavaDesktopDynamic(displayable)

        if !J2MEUtil_IsJ2ME() {
            return NewScreenRepaintProcessor(displayable)
        } else {
            return Processor_GetInstance()
        }
    panic("unreachable")
}


var ScreenRepaintProcessorFactory_classInit JavaClassInit
func ScreenRepaintProcessorFactory_EnsureInitialized() {
ScreenRepaintProcessorFactory_classInit.Ensure(func() {
ScreenRepaintProcessorFactory_Instance = NewScreenRepaintProcessorFactory()
})
}
func ScreenRepaintProcessorFactory_Instance_Access() **ScreenRepaintProcessorFactory { ScreenRepaintProcessorFactory_EnsureInitialized(); return &ScreenRepaintProcessorFactory_Instance }
