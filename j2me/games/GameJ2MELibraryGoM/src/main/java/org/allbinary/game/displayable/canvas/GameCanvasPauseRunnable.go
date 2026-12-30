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

type GameCanvasPauseRunnable struct {
    GameRunnable
    LogUtil *LogUtil
    AllBinaryGameCanvas IAllBinaryGameCanvas
}


func (this *GameCanvasPauseRunnable) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
}


func NewGameCanvasPauseRunnable(allBinaryGameCanvas IAllBinaryGameCanvas) *GameCanvasPauseRunnable {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

javaObject := new(GameCanvasPauseRunnable)
 return JavaInit_NewGameCanvasPauseRunnable(javaObject, javaObject, allBinaryGameCanvas) }
func JavaInit_NewGameCanvasPauseRunnable(this *GameCanvasPauseRunnable, javaSelf any, allBinaryGameCanvas IAllBinaryGameCanvas) *GameCanvasPauseRunnable {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

    
    JavaInit_NewGameRunnable(&this.GameRunnable, javaSelf)
    this.initFields()
        this.AllBinaryGameCanvas = allBinaryGameCanvas
    return this
}


func (this *GameCanvasPauseRunnable) Run() {
}


// throws Exception
func (this *GameCanvasPauseRunnable) ProcessLoopSleep() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            this.LogUtil.Put(commonStrings.EXCEPTION, this, commonStrings.RUN, e)
                }
            }()
            var features *Features = Features_GetInstance(); _ = features
            var isOpenGL bool = features.IsDefault(OpenGLFeatureFactory_GetInstance().OPENGL); _ = isOpenGL
            if isOpenGL {
                this.AllBinaryGameCanvas.ProcessSleep()
            }
            return
        }(); tryControl1 == 1 {
            return
        }
}
