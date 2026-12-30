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

type TextAnimation struct {
javaDesktopSelf any

    IndexedAnimation
    UpdateMyFontProcessor IMyFontProcessor
    MyFontProcessor IMyFontProcessor
    TextArrayP []string
    Anchor int
    FontHeight int
    OffsetY int
    TextChangeListener *TextChangeListener
    HasTextAlpha bool
}

// Implements UpdateMyFontInterface

// The Java class TextAnimation has subclasses so its variables are this interface
type ITextAnimation interface {
    IIndexedAnimation
    TextAnimation_() *TextAnimation
    UpdateMeasurement(graphics IGraphics)
    NextFrame()
    PaintXY(graphics IGraphics, x int, y int)
    SetAlpha(alpha int)
    PaintXYNoUpdate(graphics IGraphics, x int, y int)
    DrawLines(graphics IGraphics, x int, y int)
    SetTextWithOnMeasure(text string, textChangeListener *TextChangeListener)
    SetText(text string)
    GetTextArray() []string
    GetFontHeight() int
}

func (this *TextAnimation) TextAnimation_() *TextAnimation {
    return this
}

var TextAnimation_FontTextureOffset bool = true

func (this *TextAnimation) initFields() {
    this.UpdateMyFontProcessor = NewUpdateMyFontProcessor(this)
    this.MyFontProcessor = this.UpdateMyFontProcessor
    this.TextArrayP = StringUtil_GetInstance().ONE_EMPTY_STRING_ARRAY
    this.Anchor = (*Anchor_TOP_LEFT_Access())
    this.FontHeight = 0
    this.OffsetY = 0
    this.TextChangeListener = TextChangeListener_GetInstance()
    
}


func TextAnimation_IsFontTextureOffset() bool {
        return TextAnimation_FontTextureOffset
}


func TextAnimation_SetFontTextureOffset(fontTextureOffset bool) {
        TextAnimation_FontTextureOffset = fontTextureOffset
}


func NewTextAnimation(text string, animationBehavior IAnimationBehavior) *TextAnimation {
animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(TextAnimation)
 return JavaInit_NewTextAnimation(javaObject, javaObject, text, animationBehavior) }
func JavaInit_NewTextAnimation(this *TextAnimation, javaSelf any, text string, animationBehavior IAnimationBehavior) *TextAnimation {
this.javaDesktopSelf = javaSelf

animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewIndexedAnimation(&this.IndexedAnimation, javaSelf, animationBehavior)
        this.initFields()
        JavaDesktopDynamic[ITextAnimation](this).SetText(text)
    return this
}


func (this *TextAnimation) UpdateMeasurement(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        var font IFont = graphics.GetFont(); _ = font
        this.FontHeight = font.GetHeight()
        var adjustedFontHeight int = int(-(float64(this.FontHeight) * 2.00)); _ = adjustedFontHeight
        this.OffsetY = func() int { if TextAnimation_FontTextureOffset && SWTJOGLProcessor_GetInstance().IsJOGL() { return adjustedFontHeight }; return 0 }()
        this.TextChangeListener.OnMeasure()
        this.TextChangeListener = TextChangeListener_GetInstance()
        this.MyFontProcessor = MyFontProcessor_GetInstance()
}


// throws Exception
func (this *TextAnimation) NextFrame() {
}


func (this *TextAnimation) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        this.MyFontProcessor.Process(graphics)
        this.PaintXYNoUpdate(graphics, x, y)
}


func (this *TextAnimation) SetAlpha(alpha int) {
        this.IndexedAnimation.SetAlpha(alpha)
        this.HasTextAlpha = true
}


func (this *TextAnimation) PaintXYNoUpdate(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        if !this.HasTextAlpha || this.AlphaP >= 255 {
            this.BasicSetColorUtil.SetBasicColorP3(graphics, JavaDesktopDynamic[IAnimation](this).GetBasicColorP(), this.GetColor())
            this.DrawLines(graphics, x, y)
        } else if this.AlphaP > 0 {
            var previousColor int = graphics.GetColor(); _ = previousColor
            if tryControl1 := func() (tryControl1 int) {
                defer func() {
                graphics.SetColor(previousColor)
                }()
                var color int = (this.AlphaP << 24) | (this.GetColor() & 0x00ffffff); _ = color
                this.BasicSetColorUtil.SetBasicColorP3(graphics, JavaDesktopDynamic[IAnimation](this).GetBasicColorP(), color)
                this.DrawLines(graphics, x, y)
                return
            }(); tryControl1 == 1 {
                return
            }
        }
}


func (this *TextAnimation) DrawLines(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        var size int = len(this.TextArrayP); _ = size
        for index := int(0); index < size; index++ {
            graphics.DrawString(this.TextArrayP[index], x, y + this.OffsetY + (index * this.FontHeight), this.Anchor)
        }
}


func (this *TextAnimation) SetTextWithOnMeasure(text string, textChangeListener *TextChangeListener) {
        JavaDesktopDynamic[ITextAnimation](this).SetText(text)
        this.TextChangeListener = textChangeListener
}


func (this *TextAnimation) SetText(text string) {
        var list IBasicArrayList = NewBasicArrayListD(); _ = list
        if len(text) > 0 {
            var index int = 0; _ = index
            var startIndex int = 0; _ = startIndex
            var endIndex int = 0; _ = endIndex
            for index >= 0 {
                startIndex = index
                index = Java_StringIndexOf(text, string('\n'), startIndex)
                endIndex = index
                if index < 0 {
                    endIndex = len(text)
                }
                list.Add(text[startIndex:endIndex])
                if index < 0 {
                    break
                }
                index++
            }
        }
        if list.Size() > 0 {
            var textArray []string = make([]string, list.Size()); _ = textArray
            var size int = list.Size(); _ = size
            for index := int(0); index < size; index++ {
                textArray[index] = func() string { value := any(list.Get(index)); if value == nil { var zero string; return zero }; return value.(string) }()
            }
            this.TextArrayP = textArray
        } else {
            this.TextArrayP = StringUtil_GetInstance().ONE_EMPTY_STRING_ARRAY
        }
        this.MyFontProcessor = this.UpdateMyFontProcessor
}


func (this *TextAnimation) GetTextArray() []string {
        return this.TextArrayP
}


func (this *TextAnimation) GetFontHeight() int {
        return this.FontHeight
}

func (this *TextAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *TextAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
