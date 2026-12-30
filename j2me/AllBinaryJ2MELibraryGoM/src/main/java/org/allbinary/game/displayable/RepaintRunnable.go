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

type RepaintRunnable struct {
    ARunnable
    Canvas ICanvas
}


func (this *RepaintRunnable) initFields() {
    
}


func NewRepaintRunnable(canvas ICanvas) *RepaintRunnable {
canvas = JavaDesktopDynamic(canvas)

javaObject := new(RepaintRunnable)
 return JavaInit_NewRepaintRunnable(javaObject, javaObject, canvas) }
func JavaInit_NewRepaintRunnable(this *RepaintRunnable, javaSelf any, canvas ICanvas) *RepaintRunnable {
canvas = JavaDesktopDynamic(canvas)

    
    JavaInit_NewARunnable(&this.ARunnable, javaSelf)
    this.initFields()
        this.Canvas = canvas
    return this
}


func (this *RepaintRunnable) Run() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            logUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                }
            }()
            this.Canvas.Repaint()
            DisplayInfoSingleton_GetInstance().Process()
            return
        }(); tryControl1 == 1 {
            return
        }
}

