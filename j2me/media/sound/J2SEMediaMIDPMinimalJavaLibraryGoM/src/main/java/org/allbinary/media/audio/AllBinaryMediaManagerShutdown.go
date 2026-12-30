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

type AllBinaryMediaManagerShutdown struct {
}

var AllBinaryMediaManagerShutdown_Instance *AllBinaryMediaManagerShutdown 

func NewAllBinaryMediaManagerShutdown() *AllBinaryMediaManagerShutdown {
javaObject := new(AllBinaryMediaManagerShutdown)
 return JavaInit_NewAllBinaryMediaManagerShutdown(javaObject, javaObject) }
func JavaInit_NewAllBinaryMediaManagerShutdown(this *AllBinaryMediaManagerShutdown, javaSelf any) *AllBinaryMediaManagerShutdown {
AllBinaryMediaManagerShutdown_EnsureInitialized()

    
    return this
}


// throws Exception
func AllBinaryMediaManagerShutdown_Shutdown(soundsFactoryInterface SoundsFactoryInterface) {
soundsFactoryInterface = JavaDesktopDynamic(soundsFactoryInterface)

AllBinaryMediaManagerShutdown_EnsureInitialized()

        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        logUtil.PutF(commonStrings.START, (*AllBinaryMediaManagerShutdown_Instance_Access()), "shutdown")
        AllBinaryMediaManager_Shutdown(soundsFactoryInterface)
}

var AllBinaryMediaManagerShutdown_classInit JavaClassInit
func AllBinaryMediaManagerShutdown_EnsureInitialized() {
AllBinaryMediaManagerShutdown_classInit.Ensure(func() {
AllBinaryMediaManagerShutdown_Instance = NewAllBinaryMediaManagerShutdown()
})
}
func AllBinaryMediaManagerShutdown_Instance_Access() **AllBinaryMediaManagerShutdown { AllBinaryMediaManagerShutdown_EnsureInitialized(); return &AllBinaryMediaManagerShutdown_Instance }
