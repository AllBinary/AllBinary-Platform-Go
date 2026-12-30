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

type RunnableCanvasRefreshHelper struct {
    Processor
    RunnableCanvas IMyCanvas
}


func (this *RunnableCanvasRefreshHelper) initFields() {
    
}


func NewRunnableCanvasRefreshHelper(runnableCanvas IMyCanvas) *RunnableCanvasRefreshHelper {
runnableCanvas = JavaDesktopDynamic(runnableCanvas)

javaObject := new(RunnableCanvasRefreshHelper)
 return JavaInit_NewRunnableCanvasRefreshHelper(javaObject, javaObject, runnableCanvas) }
func JavaInit_NewRunnableCanvasRefreshHelper(this *RunnableCanvasRefreshHelper, javaSelf any, runnableCanvas IMyCanvas) *RunnableCanvasRefreshHelper {
runnableCanvas = JavaDesktopDynamic(runnableCanvas)

    
    JavaInit_NewProcessor(&this.Processor, javaSelf)
    this.initFields()
        this.RunnableCanvas = runnableCanvas
    return this
}


func (this *RunnableCanvasRefreshHelper) Process() {
        this.RunnableCanvas.Repaint()
}

