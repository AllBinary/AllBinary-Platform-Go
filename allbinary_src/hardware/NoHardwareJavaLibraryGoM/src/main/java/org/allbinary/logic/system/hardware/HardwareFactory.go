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

type HardwareFactory struct {
    SINGLETON HardwareInterface
}

var HardwareFactory_Instance *HardwareFactory 

func (this *HardwareFactory) initFields() {
    this.SINGLETON = NoHardware_GetInstance()
}


func HardwareFactory_GetInstance() *HardwareFactory {
HardwareFactory_EnsureInitialized()

        return (*HardwareFactory_Instance_Access())
}


func NewHardwareFactory() *HardwareFactory {
javaObject := new(HardwareFactory)
 return JavaInit_NewHardwareFactory(javaObject, javaObject) }
func JavaInit_NewHardwareFactory(this *HardwareFactory, javaSelf any) *HardwareFactory {
HardwareFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


// throws Exception
func (this *HardwareFactory) GetInstance(os OperatingSystemInterface) HardwareInterface {
os = JavaDesktopDynamic(os)

        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 HardwareInterface) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            panic(e)
                }
            }()
            tryControl1, tryResult1 = 1, this.SINGLETON; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


var HardwareFactory_classInit JavaClassInit
func HardwareFactory_EnsureInitialized() {
HardwareFactory_classInit.Ensure(func() {
HardwareFactory_Instance = NewHardwareFactory()
})
}
func HardwareFactory_Instance_Access() **HardwareFactory { HardwareFactory_EnsureInitialized(); return &HardwareFactory_Instance }
