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

type PopupCommandFormInputProcessor struct {
    CommandFormInputProcessor
}



func NewPopupCommandFormInputProcessor(gameKeyEventList IBasicArrayList, playerInputId int, gameCanvas IMyCanvas, form IScrollSelectionForm, popupMenuInputProcessor *PopupMenuInputProcessor) *PopupCommandFormInputProcessor {
gameKeyEventList = JavaDesktopDynamic(gameKeyEventList)

gameCanvas = JavaDesktopDynamic(gameCanvas)

form = JavaDesktopDynamic(form)

javaObject := new(PopupCommandFormInputProcessor)
 return JavaInit_NewPopupCommandFormInputProcessor(javaObject, javaObject, gameKeyEventList, playerInputId, gameCanvas, form, popupMenuInputProcessor) }
func JavaInit_NewPopupCommandFormInputProcessor(this *PopupCommandFormInputProcessor, javaSelf any, gameKeyEventList IBasicArrayList, playerInputId int, gameCanvas IMyCanvas, form IScrollSelectionForm, popupMenuInputProcessor *PopupMenuInputProcessor) *PopupCommandFormInputProcessor {
gameKeyEventList = JavaDesktopDynamic(gameKeyEventList)

gameCanvas = JavaDesktopDynamic(gameCanvas)

form = JavaDesktopDynamic(form)

    
        JavaInit_NewCommandFormInputProcessor(&this.CommandFormInputProcessor, javaSelf, gameKeyEventList, playerInputId, gameCanvas, form)
    return this
}


// throws Exception
func (this *PopupCommandFormInputProcessor) ProcessInput(key int) int {
        return this.CommandFormInputProcessor.ProcessInput(key)
}


// throws Exception
func (this *PopupCommandFormInputProcessor) ProcessMotionInput(motionGestureEvent *MotionGestureEvent) {
        this.CommandFormInputProcessor.ProcessMotionInput(motionGestureEvent)
}
