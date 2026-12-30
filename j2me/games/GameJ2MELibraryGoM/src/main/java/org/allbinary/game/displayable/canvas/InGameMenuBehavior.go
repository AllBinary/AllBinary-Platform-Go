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

type InGameMenuBehavior struct {
    BaseMenuBehavior
}

var InGameMenuBehavior_InstanceC *InGameMenuBehavior 

func NewInGameMenuBehavior() *InGameMenuBehavior {
javaObject := new(InGameMenuBehavior)
 return JavaInit_NewInGameMenuBehavior(javaObject, javaObject) }
func JavaInit_NewInGameMenuBehavior(this *InGameMenuBehavior, javaSelf any) *InGameMenuBehavior {
InGameMenuBehavior_EnsureInitialized()

    
    JavaInit_NewBaseMenuBehavior(&this.BaseMenuBehavior, javaSelf)
    return this
}


func InGameMenuBehavior_GetInstance() *InGameMenuBehavior {
InGameMenuBehavior_EnsureInitialized()

        return (*InGameMenuBehavior_InstanceC_Access())
}


// throws Exception
func (this *InGameMenuBehavior) OnDisplayChangeEvent(allBinaryGameCanvas IAllBinaryGameCanvas, displayChangeEvent *DisplayChangeEvent) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.UpdateMenuFromEvent(displayChangeEvent)
}


func (this *InGameMenuBehavior) InitSpecialPaint(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.SetNonBotPaintableP(NewGameCanvasNonBotPaintable(allBinaryGameCanvas))
}


// throws Exception
func (this *InGameMenuBehavior) InitMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.InitMenu2()
}


// throws Exception
func (this *InGameMenuBehavior) UpdateMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.InitMenu2()
}


// throws Exception
func (this *InGameMenuBehavior) PopupMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.PopupMenu2()
}


func (this *InGameMenuBehavior) CloseMenu(allBinaryGameCanvas IAllBinaryGameCanvas) {
allBinaryGameCanvas = JavaDesktopDynamic(allBinaryGameCanvas)

        allBinaryGameCanvas.CloseMenu2()
}

var InGameMenuBehavior_classInit JavaClassInit
func InGameMenuBehavior_EnsureInitialized() {
InGameMenuBehavior_classInit.Ensure(func() {
InGameMenuBehavior_InstanceC = NewInGameMenuBehavior()
})
}
func InGameMenuBehavior_InstanceC_Access() **InGameMenuBehavior { InGameMenuBehavior_EnsureInitialized(); return &InGameMenuBehavior_InstanceC }
