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

type NullCompleteMotionGestureReceiver struct {
    LogUtil *LogUtil
}

// Implements CompleteMotionGestureListenerInterface


func (this *NullCompleteMotionGestureReceiver) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewNullCompleteMotionGestureReceiver() *NullCompleteMotionGestureReceiver {
javaObject := new(NullCompleteMotionGestureReceiver)
 return JavaInit_NewNullCompleteMotionGestureReceiver(javaObject, javaObject) }
func JavaInit_NewNullCompleteMotionGestureReceiver(this *NullCompleteMotionGestureReceiver, javaSelf any) *NullCompleteMotionGestureReceiver {
    
    this.initFields()
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        this.LogUtil.PutF("Null Gesture Reciever", this, commonStrings.CONSTRUCTOR)
    return this
}


// throws Exception
func (this *NullCompleteMotionGestureReceiver) OnMotionGestureCompleted(list IBasicArrayList) {
list = JavaDesktopDynamic(list)

}

