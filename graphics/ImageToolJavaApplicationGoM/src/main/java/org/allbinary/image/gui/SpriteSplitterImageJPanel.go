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

type SpriteSplitterImageJPanel struct {
    JPanel
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    CommonSeps *CommonSeps
    ImageStrings *ImageStrings
    ImageProcessorInput *ImageProcessorInput
    Result *BufferedImage
    GenerateJButton *JButton
    HeightReductionTextField *JTextField
    IncreaseHeightTextField *JTextField
    IncreaseWidthTextField *JTextField
    JLabel1 *JLabel
    JLabel2 *JLabel
    JLabel3 *JLabel
    JLabel4 *JLabel
    JLabel5 *JLabel
    JLabel6 *JLabel
    JLabel7 *JLabel
    JLabel8 *JLabel
    JPanel1 *JPanel
    JPanel2 *JPanel
    SpriteTypeJComboBox *JComboBox[string]
    TotalAnimationsJComboBox *JComboBox[string]
    TotalFramesJComboBox *JComboBox[string]
    WidthReductionTextField *JTextField
    WriteOverOriginalJCheckBox *JCheckBox
}

// Implements ImageProcessedVisitor


func (this *SpriteSplitterImageJPanel) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.CommonSeps = CommonSeps_GetInstance()
    this.ImageStrings = ImageStrings_GetInstance()
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}


func NewSpriteSplitterImageJPanel(imageProcessorInput *ImageProcessorInput) *SpriteSplitterImageJPanel {
    this := &SpriteSplitterImageJPanel{}
        this.JPanel = *NewJPanel()
        this.initFields()
        this.InitComponents()
        this.ImageProcessorInput = imageProcessorInput
    return this
}


func (this *SpriteSplitterImageJPanel) Process() {
        NewSpriteSplitterImageJPanel_Anonymous1(this, NewThread()).Start()
}


func (this *SpriteSplitterImageJPanel) InitComponents() {
        this.WriteOverOriginalJCheckBox = NewJCheckBox()
        this.WidthReductionTextField = NewJTextField()
        this.JLabel5 = NewJLabel()
        this.JPanel1 = NewSpriteSplitterImageJPanel_Anonymous2(this, NewJPanel())
        this.JLabel4 = NewJLabel()
        this.JLabel6 = NewJLabel()
        this.HeightReductionTextField = NewJTextField()
        this.GenerateJButton = NewJButton()
        this.JPanel2 = NewJPanel()
        this.JLabel1 = NewJLabel()
        this.TotalFramesJComboBox = NewJComboBox()
        var size int = 70; _ = size
        var animationStringArray2 []string = make([]string, size - 1); _ = animationStringArray2
        for index := int(1); index < size; index++ {
            animationStringArray2[index - 1] = fmt.Sprint(index)
        }
        this.TotalFramesJComboBox.SetModel(NewDefaultComboBoxModel(animationStringArray2))
        this.JLabel2 = NewJLabel()
        this.TotalAnimationsJComboBox = NewJComboBox()
        var animationStringArray []string = make([]string, size - 1); _ = animationStringArray
        for index := int(1); index < size; index++ {
            animationStringArray[index - 1] = fmt.Sprint(index)
        }
        this.TotalAnimationsJComboBox.SetModel(NewDefaultComboBoxModel(animationStringArray))
        this.JLabel3 = NewJLabel()
        this.SpriteTypeJComboBox = NewJComboBox()
        this.SpriteTypeJComboBox.SetModel(NewDefaultComboBoxModel([]string{SpriteSplitterUtil_GetInstance().DIRECTIONAL_ANIMATIONS, SpriteSplitterUtil_GetInstance().HORIZONTAL_ANIMATIONS, SpriteSplitterUtil_GetInstance().HORIZONTAL_SPRITE}))
        this.JLabel7 = NewJLabel()
        this.IncreaseWidthTextField = NewJTextField()
        this.JLabel8 = NewJLabel()
        this.IncreaseHeightTextField = NewJTextField()
        this.WriteOverOriginalJCheckBox.SetText("Write Over Original")
        this.WriteOverOriginalJCheckBox.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous3(this, NewActionListener()))
        this.WidthReductionTextField.SetText(CommonPhoneStrings_GetInstance().ZERO)
        this.WidthReductionTextField.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous4(this, NewActionListener()))
        this.JLabel5.SetText("Less Width:")
        this.JLabel4.SetText("Results:")
        var jPanel1Layout *GroupLayout = NewGroupLayout(this.JPanel1); _ = jPanel1Layout
        this.JPanel1.SetLayout(jPanel1Layout)
        jPanel1Layout.SetHorizontalGroup(jPanel1Layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(jPanel1Layout.CreateSequentialGroup().AddComponent(this.JLabel4).AddGap(0, 0, Short_MAX_VALUE)))
        jPanel1Layout.SetVerticalGroup(jPanel1Layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(jPanel1Layout.CreateSequentialGroup().AddComponent(this.JLabel4).AddGap(0, 184, Short_MAX_VALUE)))
        this.JLabel6.SetText("Less Height:")
        this.HeightReductionTextField.SetText(CommonPhoneStrings_GetInstance().ZERO)
        this.GenerateJButton.SetText("Generate")
        this.GenerateJButton.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous5(this, NewActionListener()))
        this.JLabel1.SetText("Row Total:")
        this.TotalFramesJComboBox.SetSelectedIndex(1)
        this.TotalFramesJComboBox.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous6(this, NewActionListener()))
        this.JLabel2.SetText("Column Total :")
        this.TotalAnimationsJComboBox.SetSelectedIndex(3)
        this.TotalAnimationsJComboBox.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous7(this, NewActionListener()))
        this.JLabel3.SetText("Type:")
        this.SpriteTypeJComboBox.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous8(this, NewActionListener()))
        var jPanel2Layout *GroupLayout = NewGroupLayout(this.JPanel2); _ = jPanel2Layout
        this.JPanel2.SetLayout(jPanel2Layout)
        jPanel2Layout.SetHorizontalGroup(jPanel2Layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(GroupLayout_Alignment.TRAILING, jPanel2Layout.CreateSequentialGroup().AddContainerGap().AddComponent(this.JLabel1).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.TotalFramesJComboBox, GroupLayout_PREFERRED_SIZE, 48, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JLabel2).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.TotalAnimationsJComboBox, GroupLayout_PREFERRED_SIZE, 39, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JLabel3).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.SpriteTypeJComboBox, GroupLayout_PREFERRED_SIZE, 172, GroupLayout_PREFERRED_SIZE).AddContainerGap(GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE)))
        jPanel2Layout.SetVerticalGroup(jPanel2Layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(jPanel2Layout.CreateSequentialGroup().AddContainerGap(GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE).AddGroup(jPanel2Layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel1).AddComponent(this.TotalFramesJComboBox, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.JLabel2).AddComponent(this.TotalAnimationsJComboBox, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.JLabel3).AddComponent(this.SpriteTypeJComboBox, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE))))
        this.JLabel7.SetText("More Width:")
        this.IncreaseWidthTextField.SetText(CommonPhoneStrings_GetInstance().ZERO)
        this.IncreaseWidthTextField.AddActionListener(NewSpriteSplitterImageJPanel_Anonymous9(this, NewActionListener()))
        this.JLabel8.SetText("More Height:")
        this.IncreaseHeightTextField.SetText(CommonPhoneStrings_GetInstance().ZERO)
        var layout *GroupLayout = NewGroupLayout(this); _ = layout
        this.SetLayout(layout)
        layout.SetHorizontalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddComponent(this.JPanel2, GroupLayout_PREFERRED_SIZE, 415, Short_MAX_VALUE).AddGap(78, 78, 78)).AddGroup(layout.CreateSequentialGroup().AddContainerGap().AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddComponent(this.JPanel1, GroupLayout_DEFAULT_SIZE, GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE).AddGroup(layout.CreateSequentialGroup().AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddComponent(this.WriteOverOriginalJCheckBox).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.GenerateJButton)).AddGroup(layout.CreateSequentialGroup().AddComponent(this.JLabel5).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.WidthReductionTextField, GroupLayout_PREFERRED_SIZE, 41, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JLabel6).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.HeightReductionTextField, GroupLayout_PREFERRED_SIZE, 46, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JLabel7).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.IncreaseWidthTextField, GroupLayout_PREFERRED_SIZE, 41, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JLabel8).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.IncreaseHeightTextField, GroupLayout_PREFERRED_SIZE, 46, GroupLayout_PREFERRED_SIZE))).AddGap(0, 0, Short_MAX_VALUE))).AddContainerGap()))
        layout.SetVerticalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddComponent(this.JPanel2, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel7).AddComponent(this.IncreaseWidthTextField, GroupLayout_PREFERRED_SIZE, 22, GroupLayout_PREFERRED_SIZE).AddComponent(this.JLabel8).AddComponent(this.IncreaseHeightTextField, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE)).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel5).AddComponent(this.WidthReductionTextField, GroupLayout_PREFERRED_SIZE, 22, GroupLayout_PREFERRED_SIZE).AddComponent(this.JLabel6).AddComponent(this.HeightReductionTextField, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE))).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.WriteOverOriginalJCheckBox).AddComponent(this.GenerateJButton)).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.JPanel1, GroupLayout_DEFAULT_SIZE, GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE)))
}


func (this *SpriteSplitterImageJPanel) WriteOverOriginalJCheckBoxActionPerformed(evt *ActionEvent) {
}


func (this *SpriteSplitterImageJPanel) GenerateJButtonActionPerformed(evt *ActionEvent) {
        this.Process()
}


func (this *SpriteSplitterImageJPanel) SpriteTypeJComboBoxActionPerformed(evt *ActionEvent) {
        var spriteSplitterUtil *SpriteSplitterUtil = SpriteSplitterUtil_GetInstance(); _ = spriteSplitterUtil
        this.JLabel1.SetText(spriteSplitterUtil.ANIMATIONS_LABELS[this.SpriteTypeJComboBox.GetSelectedIndex()])
        this.JLabel2.SetText(spriteSplitterUtil.ANIMATIONS_LABELS[this.SpriteTypeJComboBox.GetSelectedIndex() + 1])
}


func (this *SpriteSplitterImageJPanel) TotalAnimationsJComboBoxActionPerformed(evt *ActionEvent) {
}


func (this *SpriteSplitterImageJPanel) TotalFramesJComboBoxActionPerformed(evt *ActionEvent) {
}


func (this *SpriteSplitterImageJPanel) WidthReductionTextFieldActionPerformed(evt *ActionEvent) {
}


func (this *SpriteSplitterImageJPanel) IncreaseWidthTextFieldActionPerformed(evt *ActionEvent) {
}


func (this *SpriteSplitterImageJPanel) GetImageProcessorInput() *ImageProcessorInput {
        return this.ImageProcessorInput
}


func (this *SpriteSplitterImageJPanel) SetImageProcessorInput(imageProcessorInput *ImageProcessorInput) {
        this.ImageProcessorInput = imageProcessorInput
}


// throws IOException
func (this *SpriteSplitterImageJPanel) Visit(generatedBufferedImage *BufferedImage, name string, index int) {
        this.LogUtil.PutF(this.CommonStrings.VISIT, this, this.CommonStrings.VISIT)
        this.Result = generatedBufferedImage
        this.GetParent().Repaint()
        var file *File = this.ImageProcessorInput.GetFiles()[index]; _ = file
        if !this.WriteOverOriginalJCheckBox.IsSelected() {
            var filePath string = file.GetAbsolutePath(); _ = filePath
            var extensionIndex int = strings.Index(filePath, string(this.ImageStrings.PNG_EXTENSION)); _ = extensionIndex
            filePath = fmt.Sprint(NewStringMaker().Append(filePath[0:extensionIndex]).Append(this.CommonSeps.UNDERSCORE).Append(name).Append(this.ImageStrings.PNG_EXTENSION))
            file = NewFile(filePath)
        }
        var isWritten bool = ImageIO_Write(func() *RenderedImage { value := any(this.Result); if value == nil { var zero *RenderedImage; return zero }; return value.(*RenderedImage) }(), this.ImageStrings.PNG, file); _ = isWritten
        this.LogUtil.PutF(fmt.Sprint(NewStringMaker().Append("File: ").Append(StringUtil_GetInstance().ToString(file)).Append(" Wrote: ").Appendboolean(isWritten)), this, this.CommonStrings.RUN)
}

// Java anonymous class body: new Thread() { ... }
type SpriteSplitterImageJPanel_Anonymous1 struct {
    Thread
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous1(outer *SpriteSplitterImageJPanel, base *Thread) *SpriteSplitterImageJPanel_Anonymous1 {
    this := &SpriteSplitterImageJPanel_Anonymous1{}
    this.Thread = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous1) Run() {
            this := jself.Outer
            _ = this
                var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
                if tryControl1 := func() (tryControl1 int) {
                    defer func() {
                        if recovered := recover(); recovered != nil {
                            e := Java_ToError(recovered)
                            _ = e
                    logUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.RUN, e)
                        }
                    }()
                    var spriteSplitterUtil *SpriteSplitterUtil = SpriteSplitterUtil_GetInstance(); _ = spriteSplitterUtil
                    var spriteType string = func() string { value := any(this.SpriteTypeJComboBox.GetSelectedItem()); if value == nil { var zero string; return zero }; return value.(string) }(); _ = spriteType
                    var totalFrames int = Java_ParseInt(func() string { value := any(this.TotalFramesJComboBox.GetSelectedItem()); if value == nil { var zero string; return zero }; return value.(string) }()); _ = totalFrames
                    var totalAnimations int = Java_ParseInt(func() string { value := any(this.TotalAnimationsJComboBox.GetSelectedItem()); if value == nil { var zero string; return zero }; return value.(string) }()); _ = totalAnimations
                    var widthReduction int = Java_ParseInt(this.WidthReductionTextField.GetText()); _ = widthReduction
                    var heightReduction int = Java_ParseInt(this.HeightReductionTextField.GetText()); _ = heightReduction
                    var increaseWidth int = Java_ParseInt(this.IncreaseWidthTextField.GetText()); _ = increaseWidth
                    var increaseHeight int = Java_ParseInt(this.IncreaseHeightTextField.GetText()); _ = increaseHeight
                    spriteSplitterUtil.Process(this.GetImageProcessorInput(), totalFrames, totalAnimations, widthReduction, heightReduction, increaseWidth, increaseHeight, spriteType, this)
                    return
                }(); tryControl1 == 1 {
                    return
                }
        }

// Java anonymous class body: new JPanel() { ... }
type SpriteSplitterImageJPanel_Anonymous2 struct {
    JPanel
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous2(outer *SpriteSplitterImageJPanel, base *JPanel) *SpriteSplitterImageJPanel_Anonymous2 {
    this := &SpriteSplitterImageJPanel_Anonymous2{}
    this.JPanel = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous2) Paint(graphics IGraphics) {
            this := jself.Outer
            _ = this
                if this.Result != nil {
                    graphics.DrawImage(this.Result, 0, 0, this.Result.GetWidth(nil), this.Result.GetHeight(nil), nil)
                }
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous3 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous3(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous3 {
    this := &SpriteSplitterImageJPanel_Anonymous3{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous3) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.WriteOverOriginalJCheckBoxActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous4 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous4(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous4 {
    this := &SpriteSplitterImageJPanel_Anonymous4{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous4) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.WidthReductionTextFieldActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous5 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous5(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous5 {
    this := &SpriteSplitterImageJPanel_Anonymous5{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous5) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.GenerateJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous6 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous6(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous6 {
    this := &SpriteSplitterImageJPanel_Anonymous6{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous6) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.TotalFramesJComboBoxActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous7 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous7(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous7 {
    this := &SpriteSplitterImageJPanel_Anonymous7{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous7) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.TotalAnimationsJComboBoxActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous8 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous8(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous8 {
    this := &SpriteSplitterImageJPanel_Anonymous8{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous8) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.SpriteTypeJComboBoxActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type SpriteSplitterImageJPanel_Anonymous9 struct {
    ActionListener
    Outer *SpriteSplitterImageJPanel
}

func NewSpriteSplitterImageJPanel_Anonymous9(outer *SpriteSplitterImageJPanel, base *ActionListener) *SpriteSplitterImageJPanel_Anonymous9 {
    this := &SpriteSplitterImageJPanel_Anonymous9{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *SpriteSplitterImageJPanel_Anonymous9) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.IncreaseWidthTextFieldActionPerformed(evt)
        }

