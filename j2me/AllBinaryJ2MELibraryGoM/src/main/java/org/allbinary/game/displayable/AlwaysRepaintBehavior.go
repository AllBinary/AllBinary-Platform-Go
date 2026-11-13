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

type AlwaysRepaintBehavior struct {
    RepaintBehavior
    NAME string
}

var AlwaysRepaintBehavior_InstanceC *AlwaysRepaintBehavior = NewAlwaysRepaintBehavior()

func (this *AlwaysRepaintBehavior) initFields() {
    this.NAME = "AlwaysRepaintBehavior"
}

func NewAlwaysRepaintBehavior() *AlwaysRepaintBehavior {
    this := &AlwaysRepaintBehavior{}
    this.RepaintBehavior = *NewRepaintBehavior()
    this.initFields()
    return this
}


func AlwaysRepaintBehavior_GetInstance() *AlwaysRepaintBehavior {
        return AlwaysRepaintBehavior_InstanceC
}


func (this *AlwaysRepaintBehavior) Repaint(canvas ICanvas) {
        var features *Features = Features_GetInstance(); _ = features
        var openGLFeatureFactory *OpenGLFeatureFactory = OpenGLFeatureFactory_GetInstance(); _ = openGLFeatureFactory
        if features.IsFeature(openGLFeatureFactory.OPENGL) {
            DisplayInfoSingleton_GetInstance().Process()
        } else {
            var thread IThread = NewThread(NewRepaintRunnable(canvas), this.NAME); _ = thread
            thread.Start()
        }
}


func (this *AlwaysRepaintBehavior) OnChangeRepaint(canvas ICanvas) {
}

