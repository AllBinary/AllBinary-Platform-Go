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

type LicenseLevelUtil struct {
}

var LicenseLevelUtil_Instance *LicenseLevelUtil 

func NewLicenseLevelUtil() *LicenseLevelUtil {
javaObject := new(LicenseLevelUtil)
 return JavaInit_NewLicenseLevelUtil(javaObject, javaObject) }
func JavaInit_NewLicenseLevelUtil(this *LicenseLevelUtil, javaSelf any) *LicenseLevelUtil {
LicenseLevelUtil_EnsureInitialized()

    
    return this
}


func LicenseLevelUtil_GetInstance() *LicenseLevelUtil {
LicenseLevelUtil_EnsureInitialized()

        return (*LicenseLevelUtil_Instance_Access())
}


func (this *LicenseLevelUtil) GetMaxLevel(maxLevel int, demoLevel int) int {
        return demoLevel
}

var LicenseLevelUtil_classInit JavaClassInit
func LicenseLevelUtil_EnsureInitialized() {
LicenseLevelUtil_classInit.Ensure(func() {
LicenseLevelUtil_Instance = NewLicenseLevelUtil()
})
}
func LicenseLevelUtil_Instance_Access() **LicenseLevelUtil { LicenseLevelUtil_EnsureInitialized(); return &LicenseLevelUtil_Instance }
