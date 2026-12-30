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

type DrawVerticalStringUtil struct {
    EMPTY_STRING string
    Anchor int
    CharHeight int
    OffsetY int
    OffsetXArray []int
}

var DrawVerticalStringUtil_Instance *DrawVerticalStringUtil 

func (this *DrawVerticalStringUtil) initFields() {
    this.EMPTY_STRING = StringUtil_GetInstance().EMPTY_STRING
    this.Anchor = (*Anchor_TOP_LEFT_Access())
    
    
    this.OffsetXArray = NullUtil_GetInstance().NULL_INT_ARRAY
}

func NewDrawVerticalStringUtil() *DrawVerticalStringUtil {
javaObject := new(DrawVerticalStringUtil)
 return JavaInit_NewDrawVerticalStringUtil(javaObject, javaObject) }
func JavaInit_NewDrawVerticalStringUtil(this *DrawVerticalStringUtil, javaSelf any) *DrawVerticalStringUtil {
DrawVerticalStringUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func DrawVerticalStringUtil_GetInstance() *DrawVerticalStringUtil {
DrawVerticalStringUtil_EnsureInitialized()

        return (*DrawVerticalStringUtil_Instance_Access())
}


func (this *DrawVerticalStringUtil) UpdateMeasurement(graphics IGraphics, string_ string) {
graphics = JavaDesktopDynamic(graphics)

        var openGLFeatureUtil *OpenGLFeatureUtil = OpenGLFeatureUtil_GetInstance(); _ = openGLFeatureUtil
        var font IFont = graphics.GetFont(); _ = font
        this.CharHeight = font.GetHeight()
        this.OffsetY = 0
        var isExact bool = !TextAnimation_IsFontTextureOffset(); _ = isExact
        if isExact {
        } else if J2MEUtil_IsHTML() {
            this.CharHeight += 1
        } else if openGLFeatureUtil.IsAnyThreed() {
            this.CharHeight += 2
            if AndroidUtil_IsAndroid() {
            } else {
                this.OffsetY = 2 + (this.CharHeight * 2 / 3)
            }
        }
        var size int = len(string_); _ = size
        var aChar rune; _ = aChar
        var offsetXArray []int = make([]int, size); _ = offsetXArray
        for index := int(size - 1); index >= 0; index-- {
            aChar = rune(string_[index])
            if isExact {
                offsetXArray[index] = -(font.CharWidth(aChar) >> 1)
            } else if openGLFeatureUtil.IsAnyThreed() {
                offsetXArray[index] = font.CharWidth(aChar) / 2
            }
        }
        this.OffsetXArray = offsetXArray
}


func (this *DrawVerticalStringUtil) PaintVerticle(graphics IGraphics, string_ string, x int, y int, anchor int) {
graphics = JavaDesktopDynamic(graphics)

        var size int = len(string_); _ = size
        var aChar rune; _ = aChar
        for index := int(size - 1); index >= 0; index-- {
            aChar = rune(string_[index])
            graphics.DrawChar(aChar, x + this.OffsetXArray[index], y + (this.CharHeight * index) + this.OffsetY, anchor)
        }
}


func (this *DrawVerticalStringUtil) DrawCenterString(graphics IGraphics, string_ string, offset int, length int, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        var width int = (graphics.GetFont().SubstringWidth(string_, offset, length) >> 1); _ = width
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            PreLogUtil_Put(JavaDesktopString(NewStringMaker().Append("Exception: stringLength: ").Appendint(len(string_)).Append(" offset: ").Appendint(offset).Append(" currentLength: ").Appendint(length)), this, "drawCenterString")
                }
            }()
            graphics.DrawSubstring(string_, offset, length, x - width, y, this.Anchor)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *DrawVerticalStringUtil) DrawCenterStrings(graphics IGraphics, stringArray []string, maxWidth int, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        var extraLines int = 0; _ = extraLines
        for index := int(0); index < len(stringArray); index++ {
            var string_ string = stringArray[index]; _ = string_
            if string_ != this.EMPTY_STRING {
                var width int = graphics.GetFont().StringWidth(string_); _ = width
                var minTotalLines int = 1; _ = minTotalLines
                if width > maxWidth {
                    minTotalLines = (width / maxWidth) + 1
                }
                var linePortion int = len(string_) / minTotalLines; _ = linePortion
                var offset int = 0; _ = offset
                var currentLength int = linePortion; _ = currentLength
                var size int = len(string_); _ = size
                for offset < size {
                    if offset + currentLength > size {
                        currentLength = size - offset
                    }
                    if offset + currentLength != size {
                        for currentLength > 0 && rune(stringArray[index][offset + currentLength]) != ' ' {
                            currentLength--
                        }
                        if currentLength <= 4 {
                            currentLength = linePortion
                        }
                    }
                    this.DrawCenterString(graphics, string_, offset, currentLength, x, y + ((index + Java_PostIncrement(&extraLines)) * this.CharHeight))
                    offset = offset + currentLength
                    currentLength = linePortion
                }
                extraLines--
            }
        }
}

var DrawVerticalStringUtil_classInit JavaClassInit
func DrawVerticalStringUtil_EnsureInitialized() {
DrawVerticalStringUtil_classInit.Ensure(func() {
DrawVerticalStringUtil_Instance = NewDrawVerticalStringUtil()
})
}
func DrawVerticalStringUtil_Instance_Access() **DrawVerticalStringUtil { DrawVerticalStringUtil_EnsureInitialized(); return &DrawVerticalStringUtil_Instance }
