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

type HideVirtualKeyboardRunnable struct {
    LogUtil *LogUtil
    Activity *Activity
}

// Implements Runnable


func (this *HideVirtualKeyboardRunnable) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}


func NewHideVirtualKeyboardRunnable(activity *Activity) *HideVirtualKeyboardRunnable {
    this := &HideVirtualKeyboardRunnable{}
    this.initFields()
        this.Activity = activity
    return this
}


func (this *HideVirtualKeyboardRunnable) Run() {
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                }
            }()
            var inputMethodManager *InputMethodManager = func() *InputMethodManager { value := any(this.Activity.GetSystemService(Context_INPUT_METHOD_SERVICE)); if value == nil { var zero *InputMethodManager; return zero }; return value.(*InputMethodManager) }(); _ = inputMethodManager
            var viewCompositeInterface ViewCompositeInterface = func() ViewCompositeInterface { value := any(this.Activity); if value == nil { var zero ViewCompositeInterface; return zero }; return value.(ViewCompositeInterface) }(); _ = viewCompositeInterface
            if viewCompositeInterface == nil {
                ForcedLogUtil_Log("Activity Null", this)
            }
            var view *View = viewCompositeInterface.GetView(); _ = view
            if view.GetWindowToken() == nil {
                this.LogUtil.PutF("Unable to hide virtual keyboard as window token is null - This usually happens during loading when the view is not attached to a window", this, commonStrings.RUN)
                tryControl1 = 1; return
            }
            var token *IBinder = view.GetWindowToken(); _ = token
            inputMethodManager.HideSoftInputFromWindow(token, 0)
            return
        }(); tryControl1 == 1 {
            return
        }
}

