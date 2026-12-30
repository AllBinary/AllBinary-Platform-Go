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

type HighScoreRunnable struct {
    ARunnable
    HighScoresCanvas *HighScoresCanvas
}


func (this *HighScoreRunnable) initFields() {
    
}


func NewHighScoreRunnable(highScoresCanvas *HighScoresCanvas) *HighScoreRunnable {
javaObject := new(HighScoreRunnable)
 return JavaInit_NewHighScoreRunnable(javaObject, javaObject, highScoresCanvas) }
func JavaInit_NewHighScoreRunnable(this *HighScoreRunnable, javaSelf any, highScoresCanvas *HighScoresCanvas) *HighScoreRunnable {
    
    JavaInit_NewARunnable(&this.ARunnable, javaSelf)
    this.initFields()
        this.HighScoresCanvas = highScoresCanvas
    return this
}


func (this *HighScoreRunnable) Run() {
        var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
        var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
        var highScoresCanvas *HighScoresCanvas = this.HighScoresCanvas; _ = highScoresCanvas
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                }
            }()
            var isHTML bool = J2MEUtil_IsHTML(); _ = isHTML
            if !isHTML {
                for !highScoresCanvas.HasPainted {
                }
                highScoresCanvas.HasPainted = false
            }
            var stringMaker *StringMaker = NewStringMaker(); _ = stringMaker
            var systemWrapper *ABSystemWrapper = ABSystemWrapper_GetInstance(); _ = systemWrapper
            var currentTimeMillis int64 = systemWrapper.CurrentTimeMillis(); _ = currentTimeMillis
            logUtil.PutF(JavaDesktopString(stringMaker.Append("HighScoresCanvas - Request repaint to be sure: ").Appendlong(currentTimeMillis)), this, commonStrings.RUN)
            highScoresCanvas.RepaintBehavior.OnChangeRepaint(highScoresCanvas)
            if !isHTML {
                for !highScoresCanvas.HasPainted {
                }
            }
            stringMaker.Delete(0, stringMaker.Length())
            logUtil.PutF(JavaDesktopString(stringMaker.Append("HighScoresCanvas - Now that the canvas has completed repaint go ahead and fetch the scores: ").Appendlong(currentTimeMillis)), this, commonStrings.RUN)
            highScoresCanvas.ExecuteUpdate()
            return
        }(); tryControl1 == 1 {
            return
        }
}
