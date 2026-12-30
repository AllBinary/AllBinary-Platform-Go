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

type PlatformRecordIdUtil struct {
    PLATFORM_SHORT_NAME string
}

var PlatformRecordIdUtil_Instance *PlatformRecordIdUtil 

func (this *PlatformRecordIdUtil) initFields() {
    this.PLATFORM_SHORT_NAME = "JME"
}

func NewPlatformRecordIdUtil() *PlatformRecordIdUtil {
javaObject := new(PlatformRecordIdUtil)
 return JavaInit_NewPlatformRecordIdUtil(javaObject, javaObject) }
func JavaInit_NewPlatformRecordIdUtil(this *PlatformRecordIdUtil, javaSelf any) *PlatformRecordIdUtil {
PlatformRecordIdUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func PlatformRecordIdUtil_GetInstance() *PlatformRecordIdUtil {
PlatformRecordIdUtil_EnsureInitialized()

        return (*PlatformRecordIdUtil_Instance_Access())
}


func (this *PlatformRecordIdUtil) GetRecordId(abeClientInformation AbeClientInformationInterface, baseRecordId string) string {
abeClientInformation = JavaDesktopDynamic(abeClientInformation)

        return JavaDesktopString(NewStringMaker().Append(abeClientInformation.ToShortString()).Append(CommonSeps_GetInstance().UNDERSCORE).Append(this.PLATFORM_SHORT_NAME).Append(baseRecordId))
}


var PlatformRecordIdUtil_classInit JavaClassInit
func PlatformRecordIdUtil_EnsureInitialized() {
PlatformRecordIdUtil_classInit.Ensure(func() {
PlatformRecordIdUtil_Instance = NewPlatformRecordIdUtil()
})
}
func PlatformRecordIdUtil_Instance_Access() **PlatformRecordIdUtil { PlatformRecordIdUtil_EnsureInitialized(); return &PlatformRecordIdUtil_Instance }
