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

//ActualPlatform
type TimeStampUtil struct {
    SimpleDataFormat *SimpleDateFormat
}

var TimeStampUtil_Instance *TimeStampUtil 

func (this *TimeStampUtil) initFields() {
    this.SimpleDataFormat = NewSimpleDateFormat("yyyy-MM-dd HH:mm:ss.SSS")
}


func TimeStampUtil_GetInstance() *TimeStampUtil {
TimeStampUtil_EnsureInitialized()

        return (*TimeStampUtil_Instance_Access())
}


func NewTimeStampUtil() *TimeStampUtil {
javaObject := new(TimeStampUtil)
 return JavaInit_NewTimeStampUtil(javaObject, javaObject) }
func JavaInit_NewTimeStampUtil(this *TimeStampUtil, javaSelf any) *TimeStampUtil {
TimeStampUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *TimeStampUtil) GetAsString() string {
        var calendar *Calendar = Calendar_GetInstance(); _ = calendar
        var date *Date = calendar.GetTime(); _ = date
        return this.SimpleDataFormat.Format(date)
}

var TimeStampUtil_classInit JavaClassInit
func TimeStampUtil_EnsureInitialized() {
TimeStampUtil_classInit.Ensure(func() {
TimeStampUtil_Instance = NewTimeStampUtil()
})
}
func TimeStampUtil_Instance_Access() **TimeStampUtil { TimeStampUtil_EnsureInitialized(); return &TimeStampUtil_Instance }
