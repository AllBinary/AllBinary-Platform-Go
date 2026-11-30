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

type TitleProgressBarPortionSetProgressRunnable struct {
    ProgressRunnable
    LogUtil *LogUtil
}


func (this *TitleProgressBarPortionSetProgressRunnable) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewTitleProgressBarPortionSetProgressRunnable(midletActivity *Activity, progressCanvas IProgressCanvas) *TitleProgressBarPortionSetProgressRunnable {
    this := &TitleProgressBarPortionSetProgressRunnable{}
        this.ProgressRunnable = *NewProgressRunnable(midletActivity, progressCanvas)
        this.initFields()
    return this
}


func (this *TitleProgressBarPortionSetProgressRunnable) Run() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                }
            }()
            var progressCanvas *AndroidBasicTitleProgressBar = func() *AndroidBasicTitleProgressBar { value := any(this.ProgressCanvas); if value == nil { var zero *AndroidBasicTitleProgressBar; return zero }; return value.(*AndroidBasicTitleProgressBar) }(); _ = progressCanvas
            this.MidletActivity.OnSetProgress(int((this.ProgressCanvas.GetValue() + this.ProgressCanvas.GetMaxValue() / float32(progressCanvas.GetPortion()))), this.ProgressCanvas.GetText())
            return
        }(); tryControl1 == 1 {
            return
        }
}

