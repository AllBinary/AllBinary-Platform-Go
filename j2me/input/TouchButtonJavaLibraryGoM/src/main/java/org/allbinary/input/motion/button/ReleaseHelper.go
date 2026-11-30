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

type ReleaseHelper struct {
    TouchButtonRecognizer *TouchButtonRecognizer
}

// The Java class ReleaseHelper has subclasses so its variables are this interface
type IReleaseHelper interface {
    ReleaseHelper_() *ReleaseHelper
    Release(touchButtonInput *TouchButtonInput, deviceId int)
}

func (this *ReleaseHelper) ReleaseHelper_() *ReleaseHelper {
    return this
}


func (this *ReleaseHelper) initFields() {
    
}


func NewReleaseHelper(touchButtonRecognizer *TouchButtonRecognizer) *ReleaseHelper {
    this := &ReleaseHelper{}
    this.initFields()
        this.TouchButtonRecognizer = touchButtonRecognizer
    return this
}


// throws Exception
func (this *ReleaseHelper) Release(touchButtonInput *TouchButtonInput, deviceId int) {
        var nextTouchButtonInput *TouchButtonInput; _ = nextTouchButtonInput
        var gameKeyEvent *GameKeyEvent; _ = gameKeyEvent
        for index := int(this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.Size() - 1); index >= 0; index-- {
            nextTouchButtonInput = this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.Get(index)
            gameKeyEvent = nextTouchButtonInput.GetGameKeyEvent()
            this.TouchButtonRecognizer.UpGameKeyEventHandler.FireEvent(gameKeyEvent)
            this.TouchButtonRecognizer.UpGameKeyEventHandler.GetInstanceForDevice(deviceId).FireEvent(gameKeyEvent)
            this.TouchButtonRecognizer.CurrentlyPressedTouchButtonSingleton.RemoveAt(index)
        }
}

