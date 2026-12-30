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

type TimeUtil struct {
}

var TimeUtil_Instance *TimeUtil 
var TimeUtil_Calendar *Calendar 

func NewTimeUtil() *TimeUtil {
javaObject := new(TimeUtil)
 return JavaInit_NewTimeUtil(javaObject, javaObject) }
func JavaInit_NewTimeUtil(this *TimeUtil, javaSelf any) *TimeUtil {
TimeUtil_EnsureInitialized()

    
    return this
}


func TimeUtil_GetInstance() *TimeUtil {
TimeUtil_EnsureInitialized()

        return (*TimeUtil_Instance_Access())
}


func (this *TimeUtil) SetCalendar(calendar *Calendar, yearString string, monthString string, dayString string, hourString string) {
        var year int = int(Java_ParseInt(yearString)); _ = year
        var month int = int(Java_ParseInt(monthString)); _ = month
        var day int = int(Java_ParseInt(dayString)); _ = day
        var hour int = int(Java_ParseInt(hourString)); _ = hour
        calendar.Set(year, month, day, hour, 0)
}


func (this *TimeUtil) SetCalendarWithTime(calendar *Calendar, yearString string, monthString string, dayString string, hourString string, minuteString string, secondString string) {
        var year int = int(Java_ParseInt(yearString)); _ = year
        var month int = int(Java_ParseInt(monthString)); _ = month
        var day int = int(Java_ParseInt(dayString)); _ = day
        var hour int = int(Java_ParseInt(hourString)); _ = hour
        var minute int = int(Java_ParseInt(minuteString)); _ = minute
        var second int = int(Java_ParseInt(secondString)); _ = second
        calendar.Set(year, month, day, hour, minute, second)
}


func (this *TimeUtil) SetExpirationCalendar(calendar *Calendar, yearsString string, monthsString string, daysString string, hoursString string, minutesString string, secondsString string) {
        var year int = calendar.Get(Calendar_YEAR) + int(Java_ParseInt(yearsString)); _ = year
        var month int = calendar.Get(Calendar_MONTH) + int(Java_ParseInt(monthsString)); _ = month
        var day int = calendar.Get(Calendar_DAY_OF_MONTH) + int(Java_ParseInt(daysString)); _ = day
        var hour int = calendar.Get(Calendar_HOUR) + int(Java_ParseInt(hoursString)); _ = hour
        var minute int = calendar.Get(Calendar_MINUTE) + int(Java_ParseInt(minutesString)); _ = minute
        var second int = calendar.Get(Calendar_SECOND) + int(Java_ParseInt(secondsString)); _ = second
        calendar.Set(year, month, day, hour, minute, second)
}


func (this *TimeUtil) GetTotalTime(yearString string, monthString string, dayString string, hourString string, minuteString string, secondString string) int64 {
        var time int64 = (*TimeUtil_Calendar_Access()).GetTimeInMillis(); _ = time
        this.SetExpirationCalendar((*TimeUtil_Calendar_Access()), yearString, monthString, dayString, hourString, minuteString, secondString)
        var timeDelta int64 = (*TimeUtil_Calendar_Access()).GetTimeInMillis(); _ = timeDelta
        return timeDelta - time
}


var TimeUtil_classInit JavaClassInit
func TimeUtil_EnsureInitialized() {
TimeUtil_classInit.Ensure(func() {
TimeUtil_Instance = NewTimeUtil()
TimeUtil_Calendar = Calendar_GetInstance()
})
}
func TimeUtil_Instance_Access() **TimeUtil { TimeUtil_EnsureInitialized(); return &TimeUtil_Instance }
func TimeUtil_Calendar_Access() **Calendar { TimeUtil_EnsureInitialized(); return &TimeUtil_Calendar }
