/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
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

type PropertyInitUtil struct {
}

var PropertyInitUtil_Instance *PropertyInitUtil 

func NewPropertyInitUtil() *PropertyInitUtil {
javaObject := new(PropertyInitUtil)
 return JavaInit_NewPropertyInitUtil(javaObject, javaObject) }
func JavaInit_NewPropertyInitUtil(this *PropertyInitUtil, javaSelf any) *PropertyInitUtil {
PropertyInitUtil_EnsureInitialized()

    
    return this
}


func PropertyInitUtil_GetInstance(value int) *PropertyInitUtil {
PropertyInitUtil_EnsureInitialized()

        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        logUtil.PutF(JavaDesktopString(NewStringMaker().Append("PropertyInitUtil: ").Appendint(value)), logUtil, commonStrings.CONSTRUCTOR)
        return (*PropertyInitUtil_Instance_Access())
}


var PropertyInitUtil_classInit JavaClassInit
func PropertyInitUtil_EnsureInitialized() {
PropertyInitUtil_classInit.Ensure(func() {
PropertyInitUtil_Instance = NewPropertyInitUtil()
})
}
func PropertyInitUtil_Instance_Access() **PropertyInitUtil { PropertyInitUtil_EnsureInitialized(); return &PropertyInitUtil_Instance }
