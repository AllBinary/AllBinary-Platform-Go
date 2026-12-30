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

var AlwaysRepaintBehavior_InstanceC *AlwaysRepaintBehavior 

func (this *AlwaysRepaintBehavior) initFields() {
    this.NAME = "AlwaysRepaintBehavior"
}

func NewAlwaysRepaintBehavior() *AlwaysRepaintBehavior {
javaObject := new(AlwaysRepaintBehavior)
 return JavaInit_NewAlwaysRepaintBehavior(javaObject, javaObject) }
func JavaInit_NewAlwaysRepaintBehavior(this *AlwaysRepaintBehavior, javaSelf any) *AlwaysRepaintBehavior {
AlwaysRepaintBehavior_EnsureInitialized()

    
    JavaInit_NewRepaintBehavior(&this.RepaintBehavior, javaSelf)
    this.initFields()
    return this
}


func AlwaysRepaintBehavior_GetInstance() *AlwaysRepaintBehavior {
AlwaysRepaintBehavior_EnsureInitialized()

        return (*AlwaysRepaintBehavior_InstanceC_Access())
}


func (this *AlwaysRepaintBehavior) Repaint(canvas ICanvas) {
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


func (this *AlwaysRepaintBehavior) OnChangeRepaint(canvas ICanvas) {
canvas = JavaDesktopDynamic(canvas)

}


var AlwaysRepaintBehavior_classInit JavaClassInit
func AlwaysRepaintBehavior_EnsureInitialized() {
AlwaysRepaintBehavior_classInit.Ensure(func() {
AlwaysRepaintBehavior_InstanceC = NewAlwaysRepaintBehavior()
})
}
func AlwaysRepaintBehavior_InstanceC_Access() **AlwaysRepaintBehavior { AlwaysRepaintBehavior_EnsureInitialized(); return &AlwaysRepaintBehavior_InstanceC }
