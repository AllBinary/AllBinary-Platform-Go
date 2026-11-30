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

type AndroidTitleProgressBar struct {
    ProgressCanvas
    ShowTitleProgressBarRunnable *AndroidTitleProgressBar_ShowTitleProgressBarRunnable
    DismissTitleProgressBarRunnable *AndroidTitleProgressBar_DismissTitleProgressBarRunnable
    ProgressDialogPortionSetProgressRunnable *AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable
    ProgressDialogSetProgressRunnable *AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable
    ProgressActivity ProgressActivityInterface
    Portion int
}


func (this *AndroidTitleProgressBar) initFields() {
    this.ShowTitleProgressBarRunnable = NewAndroidTitleProgressBar_ShowTitleProgressBarRunnable(this, this)
    this.DismissTitleProgressBarRunnable = NewAndroidTitleProgressBar_DismissTitleProgressBarRunnable(this, this)
    this.ProgressDialogPortionSetProgressRunnable = NewAndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable(this, this)
    this.ProgressDialogSetProgressRunnable = NewAndroidTitleProgressBar_TitleProgressBarSetProgressRunnable(this, this)
    this.ProgressActivity = NullProgressActivity_NULL_PROGRESS_ACTIVITY
    this.Portion = 0
}


func NewAndroidTitleProgressBar(title string, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) *AndroidTitleProgressBar {
    this := &AndroidTitleProgressBar{}
        this.ProgressCanvas = *NewProgressCanvas(title, backgroundBasicColor, foregroundBasicColor)
        this.initFields()
    return this
}


func (this *AndroidTitleProgressBar) Init_Java(activity ProgressActivityInterface) {
        this.ProgressActivity = activity
}


func (this *AndroidTitleProgressBar) IsInitialized() bool {
        if this.ProgressActivity != NullProgressActivity_NULL_PROGRESS_ACTIVITY {
            return true
        } else {
            return false
        }
    panic("unreachable")
}


func (this *AndroidTitleProgressBar) Start() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.START_METHOD_NAME, e)
                }
            }()
            this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.START_METHOD_NAME)
            this.ProgressCanvas.Start()
            this.ProgressActivity.RunOnUiThread(this.ShowTitleProgressBarRunnable)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *AndroidTitleProgressBar) End() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.END_METHOD_NAME, e)
                }
            }()
            this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.END_METHOD_NAME)
            this.ProgressActivity.RunOnUiThread(this.DismissTitleProgressBarRunnable)
            this.ProgressCanvas.End()
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *AndroidTitleProgressBar) AddPortion(value int, text string, index int) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.ADD_PORTION, e)
                }
            }()
            this.ProgressCanvas.AddPortion(value, text, index)
            this.Portion = value
            this.ProgressActivity.RunOnUiThread(this.ProgressDialogPortionSetProgressRunnable)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *AndroidTitleProgressBar) AddNormalPortion(value int, text string) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.ADD_PORTION, e)
                }
            }()
            this.ProgressCanvas.AddNormalPortion(value, text)
            this.Portion = value
            this.ProgressActivity.RunOnUiThread(this.ProgressDialogPortionSetProgressRunnable)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *AndroidTitleProgressBar) SetValue(value int) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "setValue", e)
                }
            }()
            this.ProgressCanvas.SetValue(value)
            this.ProgressActivity.RunOnUiThread(this.ProgressDialogSetProgressRunnable)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *AndroidTitleProgressBar) WaitUntilDisplayed() {
}


func (this *AndroidTitleProgressBar) Paint(graphics IGraphics) {
}

type AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable struct {
    Outer *AndroidTitleProgressBar
    AndroidTitleProgressBar *AndroidTitleProgressBar
}

// Implements Runnable


func (this *AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable) initFields() {
        
}
    

    func NewAndroidTitleProgressBar_TitleProgressBarSetProgressRunnable(outer *AndroidTitleProgressBar, androidTitleProgressBar *AndroidTitleProgressBar) *AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable {
        this := &AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable{}
        this.Outer = outer
        this.initFields()
            this.AndroidTitleProgressBar = androidTitleProgressBar
        return this
    }
    

    func (this *AndroidTitleProgressBar_TitleProgressBarSetProgressRunnable) Run() {
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                    }
                }()
                var value int = int(this.AndroidTitleProgressBar.GetValue()); _ = value
                this.AndroidTitleProgressBar.ProgressActivity.OnTitleProgressBarSetProgress(value)
                return
            }(); tryControl1 == 1 {
                return
            }
    }

type AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable struct {
    Outer *AndroidTitleProgressBar
    AndroidTitleProgressBar *AndroidTitleProgressBar
}

// Implements Runnable


func (this *AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable) initFields() {
        
}
    

    func NewAndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable(outer *AndroidTitleProgressBar, androidTitleProgressBar *AndroidTitleProgressBar) *AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable {
        this := &AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable{}
        this.Outer = outer
        this.initFields()
            this.AndroidTitleProgressBar = androidTitleProgressBar
        return this
    }
    

    func (this *AndroidTitleProgressBar_TitleProgressBarPortionSetProgressRunnable) Run() {
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                    }
                }()
                var value int = int((this.AndroidTitleProgressBar.GetValue() + this.AndroidTitleProgressBar.GetMaxValue() / float32(this.AndroidTitleProgressBar.Portion))); _ = value
                this.AndroidTitleProgressBar.ProgressActivity.OnTitleProgressBarSetProgress(value)
                return
            }(); tryControl1 == 1 {
                return
            }
    }

type AndroidTitleProgressBar_ShowTitleProgressBarRunnable struct {
    Outer *AndroidTitleProgressBar
    AndroidTitleProgressBar *AndroidTitleProgressBar
}

// Implements Runnable


func (this *AndroidTitleProgressBar_ShowTitleProgressBarRunnable) initFields() {
        
}
    

    func NewAndroidTitleProgressBar_ShowTitleProgressBarRunnable(outer *AndroidTitleProgressBar, androidTitleProgressBar *AndroidTitleProgressBar) *AndroidTitleProgressBar_ShowTitleProgressBarRunnable {
        this := &AndroidTitleProgressBar_ShowTitleProgressBarRunnable{}
        this.Outer = outer
        this.initFields()
            this.AndroidTitleProgressBar = androidTitleProgressBar
        return this
    }
    

    func (this *AndroidTitleProgressBar_ShowTitleProgressBarRunnable) Run() {
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                    }
                }()
                var maxValue int = int(this.AndroidTitleProgressBar.GetMaxValue()); _ = maxValue
                this.AndroidTitleProgressBar.ProgressActivity.OnShowTitleProgressBar(maxValue, false)
                return
            }(); tryControl1 == 1 {
                return
            }
    }

type AndroidTitleProgressBar_DismissTitleProgressBarRunnable struct {
    Outer *AndroidTitleProgressBar
    AndroidTitleProgressBar *AndroidTitleProgressBar
}

// Implements Runnable


func (this *AndroidTitleProgressBar_DismissTitleProgressBarRunnable) initFields() {
        
}
    

    func NewAndroidTitleProgressBar_DismissTitleProgressBarRunnable(outer *AndroidTitleProgressBar, androidTitleProgressBar *AndroidTitleProgressBar) *AndroidTitleProgressBar_DismissTitleProgressBarRunnable {
        this := &AndroidTitleProgressBar_DismissTitleProgressBarRunnable{}
        this.Outer = outer
        this.initFields()
            this.AndroidTitleProgressBar = androidTitleProgressBar
        return this
    }
    

    func (this *AndroidTitleProgressBar_DismissTitleProgressBarRunnable) Run() {
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                    if recovered := recover(); recovered != nil {
                        e := Java_ToError(recovered)
                        _ = e
                logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                    }
                }()
                this.AndroidTitleProgressBar.ProgressActivity.OnDismissTitleProgressBar()
                return
            }(); tryControl1 == 1 {
                return
            }
    }

