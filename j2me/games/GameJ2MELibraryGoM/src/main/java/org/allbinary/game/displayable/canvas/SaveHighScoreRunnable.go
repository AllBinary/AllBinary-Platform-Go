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

type SaveHighScoreRunnable struct {
    ProgressCanvas IProgressCanvas
    IsLast bool
    TextBox *HighScoreTextBox
}

// Implements Runnable


func (this *SaveHighScoreRunnable) initFields() {
    this.ProgressCanvas = ProgressCanvasFactory_GetInstance()
    
    
}


func NewSaveHighScoreRunnable(isLast bool, textBox *HighScoreTextBox) *SaveHighScoreRunnable {
javaObject := new(SaveHighScoreRunnable)
 return JavaInit_NewSaveHighScoreRunnable(javaObject, javaObject, isLast, textBox) }
func JavaInit_NewSaveHighScoreRunnable(this *SaveHighScoreRunnable, javaSelf any, isLast bool, textBox *HighScoreTextBox) *SaveHighScoreRunnable {
    
    this.initFields()
        this.IsLast = isLast
        this.TextBox = textBox
    return this
}


func (this *SaveHighScoreRunnable) Run() {
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            logUtil.Put(commonStrings.EXCEPTION, this, "run", e)
            this.ProgressCanvas.End()
                }
            }()
            if this.IsLast {
                this.TextBox.Submit()
            } else {
                this.TextBox.SaveHighScore()
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}
