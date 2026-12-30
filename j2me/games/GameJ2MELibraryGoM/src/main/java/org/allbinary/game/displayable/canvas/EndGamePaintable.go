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

type EndGamePaintable struct {
    Paintable
    GameCanvas IAllBinaryGameCanvas
}


func (this *EndGamePaintable) initFields() {
    
}


func NewEndGamePaintable(gameCanvas IAllBinaryGameCanvas) *EndGamePaintable {
gameCanvas = JavaDesktopDynamic(gameCanvas)

javaObject := new(EndGamePaintable)
 return JavaInit_NewEndGamePaintable(javaObject, javaObject, gameCanvas) }
func JavaInit_NewEndGamePaintable(this *EndGamePaintable, javaSelf any, gameCanvas IAllBinaryGameCanvas) *EndGamePaintable {
gameCanvas = JavaDesktopDynamic(gameCanvas)

    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.GameCanvas = gameCanvas
    return this
}


func (this *EndGamePaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.GameCanvas.PaintGameOver(graphics)
}
