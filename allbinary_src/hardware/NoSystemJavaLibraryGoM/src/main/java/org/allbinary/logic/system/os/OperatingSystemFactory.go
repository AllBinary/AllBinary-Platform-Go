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

type OperatingSystemFactory struct {
    LogUtil *LogUtil
    GenericOperatingSystem IGenericOperatingSystem
}

var OperatingSystemFactory_Instance *OperatingSystemFactory 

func (this *OperatingSystemFactory) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.GenericOperatingSystem = (*NoOperatingSystem_NO_OPERATING_SYSTEM_Access())
}


func OperatingSystemFactory_GetInstance() *OperatingSystemFactory {
OperatingSystemFactory_EnsureInitialized()

        return (*OperatingSystemFactory_Instance_Access())
}


func NewOperatingSystemFactory() *OperatingSystemFactory {
javaObject := new(OperatingSystemFactory)
 return JavaInit_NewOperatingSystemFactory(javaObject, javaObject) }
func JavaInit_NewOperatingSystemFactory(this *OperatingSystemFactory, javaSelf any) *OperatingSystemFactory {
OperatingSystemFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


// synchronized
func (this *OperatingSystemFactory) GetOperatingSystemInstance() IGenericOperatingSystem {
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 IGenericOperatingSystem) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(commonStrings.EXCEPTION, this, commonStrings.GET_INSTANCE, e)
                }
            }()
            var osString string = JavaDesktopString(NewStringMaker().Append("OperatingSystem Info: ").Append(JavaDesktopString(this.GenericOperatingSystem))); _ = osString
            fmt.Println(osString)
            this.LogUtil.PutF(osString, this, commonStrings.GET_INSTANCE)
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        return this.GenericOperatingSystem
}


var OperatingSystemFactory_classInit JavaClassInit
func OperatingSystemFactory_EnsureInitialized() {
OperatingSystemFactory_classInit.Ensure(func() {
OperatingSystemFactory_Instance = NewOperatingSystemFactory()
})
}
func OperatingSystemFactory_Instance_Access() **OperatingSystemFactory { OperatingSystemFactory_EnsureInitialized(); return &OperatingSystemFactory_Instance }
