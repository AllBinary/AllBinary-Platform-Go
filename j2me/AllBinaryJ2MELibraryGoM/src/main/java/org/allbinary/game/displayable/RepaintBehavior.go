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

type RepaintBehavior struct {
javaDesktopSelf any

    LogUtil *LogUtil
    NAME string
}

// The Java class RepaintBehavior has subclasses so its variables are this interface
type IRepaintBehavior interface {
    RepaintBehavior_() *RepaintBehavior
    Repaint(canvas ICanvas)
    OnChangeRepaint(canvas ICanvas)
}

func (this *RepaintBehavior) RepaintBehavior_() *RepaintBehavior {
    return this
}

var RepaintBehavior_Instance IRepaintBehavior 

func (this *RepaintBehavior) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.NAME = "RepaintBehavior"
}

func NewRepaintBehavior() *RepaintBehavior {
javaObject := new(RepaintBehavior)
 return JavaInit_NewRepaintBehavior(javaObject, javaObject) }
func JavaInit_NewRepaintBehavior(this *RepaintBehavior, javaSelf any) *RepaintBehavior {
this.javaDesktopSelf = javaSelf

RepaintBehavior_EnsureInitialized()

    
    this.initFields()
    return this
}


func RepaintBehavior_GetInstance() IRepaintBehavior {
RepaintBehavior_EnsureInitialized()

        return (*RepaintBehavior_Instance_Access())
}


func (this *RepaintBehavior) Repaint(canvas ICanvas) {
canvas = JavaDesktopDynamic(canvas)

}


func (this *RepaintBehavior) OnChangeRepaint(canvas ICanvas) {
canvas = JavaDesktopDynamic(canvas)

        var features *Features = Features_GetInstance(); _ = features
        var openGLFeatureFactory *OpenGLFeatureFactory = OpenGLFeatureFactory_GetInstance(); _ = openGLFeatureFactory
        if features.IsFeature(openGLFeatureFactory.OPENGL) {
            DisplayInfoSingleton_GetInstance().Process()
        } else {
            var thread IThread = NewThread(NewRepaintRunnable(canvas), this.NAME); _ = thread
            thread.Start()
        }
}


var RepaintBehavior_classInit JavaClassInit
func RepaintBehavior_EnsureInitialized() {
RepaintBehavior_classInit.Ensure(func() {
RepaintBehavior_Instance = NewRepaintBehavior()
})
}
func RepaintBehavior_Instance_Access() *IRepaintBehavior { RepaintBehavior_EnsureInitialized(); return &RepaintBehavior_Instance }

func (this *RepaintBehavior) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *RepaintBehavior) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
