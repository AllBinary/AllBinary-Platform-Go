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

type MultitouchReleaseHelper struct {
    ReleaseHelper
}



func NewMultitouchReleaseHelper(touchButtonRecognizer *TouchButtonRecognizer) *MultitouchReleaseHelper {
javaObject := new(MultitouchReleaseHelper)
 return JavaInit_NewMultitouchReleaseHelper(javaObject, javaObject, touchButtonRecognizer) }
func JavaInit_NewMultitouchReleaseHelper(this *MultitouchReleaseHelper, javaSelf any, touchButtonRecognizer *TouchButtonRecognizer) *MultitouchReleaseHelper {
    
        JavaInit_NewReleaseHelper(&this.ReleaseHelper, javaSelf, touchButtonRecognizer)
    return this
}


// throws Exception
func (this *MultitouchReleaseHelper) Release(touchButtonInput *TouchButtonInput, deviceId int) {
        var cancelTouchButtonInput *TouchButtonInput = CancelTouchButtonInputFactory_GetInstance().GetCancel(touchButtonInput); _ = cancelTouchButtonInput
        var nextTouchButtonInput *TouchButtonInput; _ = nextTouchButtonInput
        var gameKeyEvent *GameKeyEvent; _ = gameKeyEvent
        for index := int(this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.Size() - 1); index >= 0; index-- {
            nextTouchButtonInput = this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.Get(index)
            if cancelTouchButtonInput == nextTouchButtonInput {
                gameKeyEvent = nextTouchButtonInput.GetGameKeyEvent()
                this.TouchButtonRecognizer.UpGameKeyEventHandler.FireEvent(gameKeyEvent)
                this.TouchButtonRecognizer.UpGameKeyEventHandler.GetInstanceForDevice(deviceId).FireEvent(gameKeyEvent)
                this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.RemoveAt(index)
            }
        }
}

