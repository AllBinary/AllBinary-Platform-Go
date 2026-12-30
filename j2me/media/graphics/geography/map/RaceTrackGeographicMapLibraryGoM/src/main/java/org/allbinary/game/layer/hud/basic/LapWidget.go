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

type LapWidget struct {
    BasicHud
    LAP_STR string
    OF_STR string
    String_ string
}


func (this *LapWidget) initFields() {
    this.LAP_STR = "Lap "
    this.OF_STR = " of "
    this.String_ = StringUtil_GetInstance().EMPTY_STRING
}


func NewLapWidget(location int, direction int, basicColor *BasicColor) *LapWidget {
javaObject := new(LapWidget)
 return JavaInit_NewLapWidget(javaObject, javaObject, location, direction, basicColor) }
func JavaInit_NewLapWidget(this *LapWidget, javaSelf any, location int, direction int, basicColor *BasicColor) *LapWidget {
    
        JavaInit_NewBasicHud(&this.BasicHud, javaSelf, location, direction, 2, basicColor)
        this.initFields()
        this.UpdateMaxHeight = 15
        this.UpdateMaxWidth = 40
    return this
}


func (this *LapWidget) Update(lapInfo *LapInfo) {
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        stringBuffer.Delete(0, stringBuffer.Length())
        stringBuffer.Append(this.LAP_STR)
        stringBuffer.Appendint(lapInfo.GetCurrentLap())
        stringBuffer.Append(this.OF_STR)
        stringBuffer.Appendint(lapInfo.GetTotalLaps())
        this.String_ = JavaDesktopString(stringBuffer)
}


func (this *LapWidget) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.BasicHud.PaintString(graphics, this.String_)
}
