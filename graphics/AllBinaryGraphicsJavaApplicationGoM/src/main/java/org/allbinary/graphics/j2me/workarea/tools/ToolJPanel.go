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

type ToolJPanel struct {
    JPanel
    ArcJButton *JButton
    CharJButton *JButton
    ColorJList *JList
    ColorJPanel *JPanel
    DottedArcJButton *JButton
    DottedFillArcJButton *JButton
    DottedFillRectJButton *JButton
    DottedFillRountRectJButton *JButton
    DottedLineJButton *JButton
    DottedRectButton *JButton
    FillArcJButton *JButton
    FillRectJButton *JButton
    FillRoundRectJButton *JButton
    ImageJButton *JButton
    LineJButton *JButton
    RectJButton *JButton
    RoundRectJButton *JButton
    StringJButton *JButton
}


func (this *ToolJPanel) initFields() {
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}


func NewToolJPanel() *ToolJPanel {
    this := &ToolJPanel{}
    this.JPanel = *NewJPanel()
    this.initFields()
        this.InitComponents()
    return this
}


func (this *ToolJPanel) InitComponents() {
        this.LineJButton = NewJButton()
        this.RectJButton = NewJButton()
        this.ArcJButton = NewJButton()
        this.StringJButton = NewJButton()
        this.CharJButton = NewJButton()
        this.RoundRectJButton = NewJButton()
        this.ImageJButton = NewJButton()
        this.FillArcJButton = NewJButton()
        this.FillRectJButton = NewJButton()
        this.FillRoundRectJButton = NewJButton()
        this.DottedLineJButton = NewJButton()
        this.DottedRectButton = NewJButton()
        this.DottedArcJButton = NewJButton()
        this.DottedFillRectJButton = NewJButton()
        this.DottedFillArcJButton = NewJButton()
        this.DottedFillRountRectJButton = NewJButton()
        this.ColorJPanel = NewJPanel()
        this.ColorJList = NewJList()
        this.SetLayout(NewGridLayout(17, 1))
        this.LineJButton.SetFont(NewFont("Dialog", 0, 10))
        this.LineJButton.SetText(LinesGraphicItem_GetStaticName())
        this.LineJButton.AddMouseListener(NewToolJPanel_Anonymous1(this, NewMouseAdapter()))
        this.Add(this.LineJButton)
        this.RectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.RectJButton.SetText("Rect")
        this.RectJButton.AddMouseListener(NewToolJPanel_Anonymous2(this, NewMouseAdapter()))
        this.Add(this.RectJButton)
        this.ArcJButton.SetFont(NewFont("Dialog", 0, 10))
        this.ArcJButton.SetText("Arc")
        this.ArcJButton.AddMouseListener(NewToolJPanel_Anonymous3(this, NewMouseAdapter()))
        this.Add(this.ArcJButton)
        this.StringJButton.SetFont(NewFont("Dialog", 0, 10))
        this.StringJButton.SetText("String")
        this.StringJButton.AddMouseListener(NewToolJPanel_Anonymous4(this, NewMouseAdapter()))
        this.Add(this.StringJButton)
        this.CharJButton.SetFont(NewFont("Dialog", 0, 10))
        this.CharJButton.SetText("Char")
        this.CharJButton.AddMouseListener(NewToolJPanel_Anonymous5(this, NewMouseAdapter()))
        this.Add(this.CharJButton)
        this.RoundRectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.RoundRectJButton.SetText("Round Rect")
        this.RoundRectJButton.AddMouseListener(NewToolJPanel_Anonymous6(this, NewMouseAdapter()))
        this.Add(this.RoundRectJButton)
        this.ImageJButton.SetFont(NewFont("Dialog", 0, 10))
        this.ImageJButton.SetText("Image")
        this.ImageJButton.AddMouseListener(NewToolJPanel_Anonymous7(this, NewMouseAdapter()))
        this.Add(this.ImageJButton)
        this.FillArcJButton.SetFont(NewFont("Dialog", 0, 10))
        this.FillArcJButton.SetText("Fill Arc")
        this.FillArcJButton.AddMouseListener(NewToolJPanel_Anonymous8(this, NewMouseAdapter()))
        this.Add(this.FillArcJButton)
        this.FillRectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.FillRectJButton.SetText("Fill Rect")
        this.FillRectJButton.AddMouseListener(NewToolJPanel_Anonymous9(this, NewMouseAdapter()))
        this.Add(this.FillRectJButton)
        this.FillRoundRectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.FillRoundRectJButton.SetText("Fill Rnd Rect")
        this.FillRoundRectJButton.AddMouseListener(NewToolJPanel_Anonymous10(this, NewMouseAdapter()))
        this.Add(this.FillRoundRectJButton)
        this.DottedLineJButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedLineJButton.SetText("Dot Line")
        this.DottedLineJButton.AddMouseListener(NewToolJPanel_Anonymous11(this, NewMouseAdapter()))
        this.Add(this.DottedLineJButton)
        this.DottedRectButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedRectButton.SetText("Dot Rect")
        this.DottedRectButton.AddMouseListener(NewToolJPanel_Anonymous12(this, NewMouseAdapter()))
        this.Add(this.DottedRectButton)
        this.DottedArcJButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedArcJButton.SetText("Dot Arc")
        this.DottedArcJButton.AddMouseListener(NewToolJPanel_Anonymous13(this, NewMouseAdapter()))
        this.Add(this.DottedArcJButton)
        this.DottedFillRectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedFillRectJButton.SetText("Dot Fill Rect")
        this.DottedFillRectJButton.AddMouseListener(NewToolJPanel_Anonymous14(this, NewMouseAdapter()))
        this.Add(this.DottedFillRectJButton)
        this.DottedFillArcJButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedFillArcJButton.SetText("Dot Fill Arc")
        this.DottedFillArcJButton.AddMouseListener(NewToolJPanel_Anonymous15(this, NewMouseAdapter()))
        this.Add(this.DottedFillArcJButton)
        this.DottedFillRountRectJButton.SetFont(NewFont("Dialog", 0, 10))
        this.DottedFillRountRectJButton.SetText("Dot Fill Rnd Rect")
        this.DottedFillRountRectJButton.AddMouseListener(NewToolJPanel_Anonymous16(this, NewMouseAdapter()))
        this.Add(this.DottedFillRountRectJButton)
        this.ColorJPanel.SetLayout(NewGridLayout(1, 1))
        this.ColorJPanel.Add(this.ColorJList)
        this.Add(this.ColorJPanel)
}


func (this *ToolJPanel) DottedFillRountRectJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedFillRountRectJButton.GetText())
}


func (this *ToolJPanel) DottedFillArcJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedFillArcJButton.GetText())
}


func (this *ToolJPanel) DottedFillRectJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedFillRectJButton.GetText())
}


func (this *ToolJPanel) DottedArcJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedArcJButton.GetText())
}


func (this *ToolJPanel) DottedRectButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedRectButton.GetText())
}


func (this *ToolJPanel) DottedLineJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.DottedLineJButton.GetText())
}


func (this *ToolJPanel) FillRoundRectJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.FillRoundRectJButton.GetText())
}


func (this *ToolJPanel) FillRectJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.FillRectJButton.GetText())
}


func (this *ToolJPanel) FillArcJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.FillArcJButton.GetText())
}


func (this *ToolJPanel) ImageJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.ImageJButton.GetText())
}


func (this *ToolJPanel) RoundRectJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.RoundRectJButton.GetText())
}


func (this *ToolJPanel) CharJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.CharJButton.GetText())
}


func (this *ToolJPanel) StringJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.StringJButton.GetText())
}


func (this *ToolJPanel) ArcJButtonMousePressed(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.ArcJButton.GetText())
}


func (this *ToolJPanel) RectJButtonMouseClicked(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.RectJButton.GetText())
}


func (this *ToolJPanel) LineJButtonMouseClicked(evt *MouseEvent) {
        ToolFactory_GetInstance().SetSelectedTool(this.LineJButton.GetText())
}

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous1 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous1(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous1 {
    this := &ToolJPanel_Anonymous1{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous1) MouseClicked(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.LineJButtonMouseClicked(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous2 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous2(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous2 {
    this := &ToolJPanel_Anonymous2{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous2) MouseClicked(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.RectJButtonMouseClicked(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous3 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous3(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous3 {
    this := &ToolJPanel_Anonymous3{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous3) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.ArcJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous4 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous4(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous4 {
    this := &ToolJPanel_Anonymous4{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous4) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.StringJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous5 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous5(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous5 {
    this := &ToolJPanel_Anonymous5{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous5) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.CharJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous6 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous6(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous6 {
    this := &ToolJPanel_Anonymous6{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous6) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.RoundRectJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous7 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous7(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous7 {
    this := &ToolJPanel_Anonymous7{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous7) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.ImageJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous8 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous8(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous8 {
    this := &ToolJPanel_Anonymous8{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous8) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.FillArcJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous9 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous9(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous9 {
    this := &ToolJPanel_Anonymous9{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous9) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.FillRectJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous10 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous10(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous10 {
    this := &ToolJPanel_Anonymous10{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous10) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.FillRoundRectJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous11 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous11(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous11 {
    this := &ToolJPanel_Anonymous11{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous11) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedLineJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous12 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous12(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous12 {
    this := &ToolJPanel_Anonymous12{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous12) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedRectButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous13 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous13(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous13 {
    this := &ToolJPanel_Anonymous13{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous13) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedArcJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous14 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous14(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous14 {
    this := &ToolJPanel_Anonymous14{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous14) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedFillRectJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous15 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous15(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous15 {
    this := &ToolJPanel_Anonymous15{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous15) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedFillArcJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type ToolJPanel_Anonymous16 struct {
    MouseAdapter
    Outer *ToolJPanel
}

func NewToolJPanel_Anonymous16(outer *ToolJPanel, base *MouseAdapter) *ToolJPanel_Anonymous16 {
    this := &ToolJPanel_Anonymous16{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *ToolJPanel_Anonymous16) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.DottedFillRountRectJButtonMousePressed(evt)
        }

