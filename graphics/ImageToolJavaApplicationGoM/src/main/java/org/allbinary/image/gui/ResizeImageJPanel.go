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

type ResizeImageJPanel struct {
    JPanel
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    ImageProcessorInput *ImageProcessorInput
    AboveJButton *JButton
    AdjustFor16AboveJButton *JButton
    AdjustFor16BelowJButton *JButton
    FloatPercentJTextField *JTextField
    JComboBox1 *JComboBox[string]
    JLabel1 *JLabel
    JLabel2 *JLabel
    JLabel3 *JLabel
    JTextField1 *JTextField
    JTextField2 *JTextField
    UpdateJButton *JButton
}

// Implements ImageProcessorInputCompositeInterface


func (this *ResizeImageJPanel) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    
    
    
    
    
    
    
    
    
    
    
    
}


func NewResizeImageJPanel(imageProcessorInput *ImageProcessorInput) *ResizeImageJPanel {
    this := &ResizeImageJPanel{}
        this.JPanel = *NewJPanel()
        this.initFields()
        this.InitComponents()
        this.ImageProcessorInput = imageProcessorInput
        var numberStringArray []string = make([]string, 101); _ = numberStringArray
        numberStringArray[0] = fmt.Sprint(-1)
        for index := int(1); index < 100; index++ {
            numberStringArray[index] = fmt.Sprint(index)
        }
        this.JComboBox1.SetModel(NewDefaultComboBoxModel(numberStringArray))
        var araster *Raster = this.ImageProcessorInput.GetBufferedImageArray()[0].GetAlphaRaster(); _ = araster
        if araster == nil {
            fmt.Println("there is no Alpha channel!!!!!!!!!")
        } else {
            fmt.Println("Alpha channel found !")
        }
    return this
}


func (this *ResizeImageJPanel) Process() {
        NewResizeImageJPanel_Anonymous1(this, NewThread()).Start()
}


func (this *ResizeImageJPanel) Update() {
        NewResizeImageJPanel_Anonymous2(this, NewThread()).Start()
}


func (this *ResizeImageJPanel) UpdateFor16Above() {
        NewResizeImageJPanel_Anonymous3(this, NewThread()).Start()
}


func (this *ResizeImageJPanel) UpdateFor16Below() {
        NewResizeImageJPanel_Anonymous4(this, NewThread()).Start()
}


func (this *ResizeImageJPanel) GetImageProcessorInput() *ImageProcessorInput {
        return this.ImageProcessorInput
}


func (this *ResizeImageJPanel) SetImageProcessorInput(imageProcessorInput *ImageProcessorInput) {
        this.ImageProcessorInput = imageProcessorInput
}


func (this *ResizeImageJPanel) InitComponents() {
        this.JLabel1 = NewJLabel()
        this.JComboBox1 = NewJComboBox()
        this.AboveJButton = NewJButton()
        this.JTextField1 = NewJTextField()
        this.JLabel2 = NewJLabel()
        this.JLabel3 = NewJLabel()
        this.JTextField2 = NewJTextField()
        this.UpdateJButton = NewJButton()
        this.FloatPercentJTextField = NewJTextField()
        this.AdjustFor16AboveJButton = NewJButton()
        this.AdjustFor16BelowJButton = NewJButton()
        this.JLabel1.SetText("Percent:")
        this.JComboBox1.SetModel(NewDefaultComboBoxModel([]string{"Item 1", "Item 2", "Item 3", "Item 4"}))
        this.AboveJButton.SetText("Process")
        this.AboveJButton.AddActionListener(NewResizeImageJPanel_Anonymous5(this, NewActionListener()))
        this.JLabel2.SetText("Width:")
        this.JLabel3.SetText("Height:")
        this.UpdateJButton.SetText("Update")
        this.UpdateJButton.AddActionListener(NewResizeImageJPanel_Anonymous6(this, NewActionListener()))
        this.FloatPercentJTextField.SetText("-1.000000")
        this.FloatPercentJTextField.SetMinimumSize(NewDimension(120, 22))
        this.AdjustFor16AboveJButton.SetText("Adjust for 16 Above")
        this.AdjustFor16AboveJButton.AddActionListener(NewResizeImageJPanel_Anonymous7(this, NewActionListener()))
        this.AdjustFor16BelowJButton.SetText("Adjust for 16 Below")
        this.AdjustFor16BelowJButton.AddActionListener(NewResizeImageJPanel_Anonymous8(this, NewActionListener()))
        var layout *GroupLayout = NewGroupLayout(this); _ = layout
        this.SetLayout(layout)
        layout.SetHorizontalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddContainerGap().AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddComponent(this.JLabel1).AddComponent(this.JLabel2).AddComponent(this.JLabel3)).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING, false).AddComponent(this.JComboBox1, 0, GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE).AddComponent(this.JTextField1).AddComponent(this.JTextField2)).AddPreferredGap(LayoutStyle_ComponentPlacement.UNRELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddComponent(this.FloatPercentJTextField, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.AdjustFor16AboveJButton).AddComponent(this.AdjustFor16BelowJButton)).AddContainerGap(GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE)).AddGroup(layout.CreateSequentialGroup().AddComponent(this.UpdateJButton).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.AboveJButton).AddGap(0, 250, Short_MAX_VALUE)))
        layout.SetVerticalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddContainerGap().AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel1).AddComponent(this.JComboBox1, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.FloatPercentJTextField, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE)).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JTextField1, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.JLabel2).AddComponent(this.AdjustFor16AboveJButton)).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel3).AddComponent(this.JTextField2, GroupLayout_PREFERRED_SIZE, GroupLayout_DEFAULT_SIZE, GroupLayout_PREFERRED_SIZE).AddComponent(this.AdjustFor16BelowJButton)).AddGap(18, 18, 18).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.AboveJButton).AddComponent(this.UpdateJButton)).AddContainerGap(175, Short_MAX_VALUE)))
}


func (this *ResizeImageJPanel) AboveJButtonActionPerformed(evt *ActionEvent) {
        this.Process()
}


func (this *ResizeImageJPanel) UpdateJButtonActionPerformed(evt *ActionEvent) {
        this.Update()
}


func (this *ResizeImageJPanel) AdjustFor16AboveJButtonActionPerformed(evt *ActionEvent) {
        this.UpdateFor16Above()
}


func (this *ResizeImageJPanel) AdjustFor16BelowJButtonActionPerformed(evt *ActionEvent) {
        this.UpdateFor16Below()
}

// Java anonymous class body: new Thread() { ... }
type ResizeImageJPanel_Anonymous1 struct {
    Thread
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous1(outer *ResizeImageJPanel, base *Thread) *ResizeImageJPanel_Anonymous1 {
    this := &ResizeImageJPanel_Anonymous1{}
    this.Thread = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous1) Run() {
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
                    var imageUtil *ImageUtil = ImageUtil_GetInstance(); _ = imageUtil
                    var percent int = Java_ParseInt(func() string { value := any(this.JComboBox1.GetSelectedItem()); if value == nil { var zero string; return zero }; return value.(string) }()); _ = percent
                    var percentAsFloat float32 = Java_ParseFloat(this.FloatPercentJTextField.GetText()); _ = percentAsFloat
                    var imageProcessorInput *ImageProcessorInput = this.GetImageProcessorInput(); _ = imageProcessorInput
                    var files []*File = imageProcessorInput.GetFiles(); _ = files
                    var generatedBufferedImageArray []*BufferedImage = nil; _ = generatedBufferedImageArray
                    if int(percentAsFloat) != -1 {
                        generatedBufferedImageArray = imageUtil.CreateBufferedImage2(imageProcessorInput.GetBufferedImageArray(), percentAsFloat, true)
                    } else if int(percent) != -1 {
                        generatedBufferedImageArray = imageUtil.CreateBufferedImageForResize(imageProcessorInput.GetBufferedImageArray(), percent, true)
                    } else {
                        var width int = Java_ParseInt(func() string { value := any(this.JTextField1.GetText()); if value == nil { var zero string; return zero }; return value.(string) }()); _ = width
                        var height int = Java_ParseInt(func() string { value := any(this.JTextField2.GetText()); if value == nil { var zero string; return zero }; return value.(string) }()); _ = height
                        generatedBufferedImageArray = imageUtil.CreateBufferedImage3(imageProcessorInput.GetBufferedImageArray(), width, height, true)
                    }
                    var araster *Raster = generatedBufferedImageArray[0].GetAlphaRaster(); _ = araster
                    if araster == nil {
                        fmt.Println("No Alpha Channel In Result")
                    } else {
                        fmt.Println("Found Alpha Channel In Result")
                    }
                    var imagePersistanceUtil *ImagePersistanceUtil = ImagePersistanceUtil_GetInstance(); _ = imagePersistanceUtil
                    for index := int(0); index < len(generatedBufferedImageArray); index++ {
                        imagePersistanceUtil.SaveWithBatik(FileWrapperUtil_WrapFile(files[index]), generatedBufferedImageArray[index])
                    }
                    this.GetParent().Repaint()
                    return
                }(); tryControl1 == 1 {
                    return
                }
        }

// Java anonymous class body: new Thread() { ... }
type ResizeImageJPanel_Anonymous2 struct {
    Thread
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous2(outer *ResizeImageJPanel, base *Thread) *ResizeImageJPanel_Anonymous2 {
    this := &ResizeImageJPanel_Anonymous2{}
    this.Thread = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous2) Run() {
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
                    var imageProcessorInput *ImageProcessorInput = this.GetImageProcessorInput(); _ = imageProcessorInput
                    var size int = len(imageProcessorInput.GetBufferedImageArray()); _ = size
                    var bufferedImageArray []*BufferedImage = imageProcessorInput.GetBufferedImageArray(); _ = bufferedImageArray
                    var bufferedImage *BufferedImage; _ = bufferedImage
                    for index := int(0); index < size; index++ {
                        bufferedImage = bufferedImageArray[0]
                        this.JTextField1.SetText(fmt.Sprint(bufferedImage.GetWidth()))
                        this.JTextField2.SetText(fmt.Sprint(bufferedImage.GetHeight()))
                    }
                    this.GetParent().Repaint()
                    return
                }(); tryControl1 == 1 {
                    return
                }
        }

// Java anonymous class body: new Thread() { ... }
type ResizeImageJPanel_Anonymous3 struct {
    Thread
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous3(outer *ResizeImageJPanel, base *Thread) *ResizeImageJPanel_Anonymous3 {
    this := &ResizeImageJPanel_Anonymous3{}
    this.Thread = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous3) Run() {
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
                    var imageProcessorInput *ImageProcessorInput = this.GetImageProcessorInput(); _ = imageProcessorInput
                    var size int = len(imageProcessorInput.GetBufferedImageArray()); _ = size
                    var bufferedImageArray []*BufferedImage = imageProcessorInput.GetBufferedImageArray(); _ = bufferedImageArray
                    var bufferedImage *BufferedImage; _ = bufferedImage
                    for index := int(0); index < size; index++ {
                        bufferedImage = bufferedImageArray[0]
                        this.JTextField1.SetText(fmt.Sprint(bufferedImage.GetWidth() / 16 * 16))
                        this.JTextField2.SetText(fmt.Sprint(bufferedImage.GetHeight() / 16 * 16))
                    }
                    this.GetParent().Repaint()
                    return
                }(); tryControl1 == 1 {
                    return
                }
        }

// Java anonymous class body: new Thread() { ... }
type ResizeImageJPanel_Anonymous4 struct {
    Thread
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous4(outer *ResizeImageJPanel, base *Thread) *ResizeImageJPanel_Anonymous4 {
    this := &ResizeImageJPanel_Anonymous4{}
    this.Thread = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous4) Run() {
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
                    var imageProcessorInput *ImageProcessorInput = this.GetImageProcessorInput(); _ = imageProcessorInput
                    var size int = len(imageProcessorInput.GetBufferedImageArray()); _ = size
                    var bufferedImageArray []*BufferedImage = imageProcessorInput.GetBufferedImageArray(); _ = bufferedImageArray
                    var bufferedImage *BufferedImage; _ = bufferedImage
                    for index := int(0); index < size; index++ {
                        bufferedImage = bufferedImageArray[0]
                        this.JTextField1.SetText(fmt.Sprint(((bufferedImage.GetWidth() / 16) + 1) * 16))
                        this.JTextField2.SetText(fmt.Sprint(((bufferedImage.GetHeight() / 16) + 1) * 16))
                    }
                    this.GetParent().Repaint()
                    return
                }(); tryControl1 == 1 {
                    return
                }
        }

// Java anonymous class body: new ActionListener() { ... }
type ResizeImageJPanel_Anonymous5 struct {
    ActionListener
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous5(outer *ResizeImageJPanel, base *ActionListener) *ResizeImageJPanel_Anonymous5 {
    this := &ResizeImageJPanel_Anonymous5{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous5) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.AboveJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type ResizeImageJPanel_Anonymous6 struct {
    ActionListener
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous6(outer *ResizeImageJPanel, base *ActionListener) *ResizeImageJPanel_Anonymous6 {
    this := &ResizeImageJPanel_Anonymous6{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous6) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.UpdateJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type ResizeImageJPanel_Anonymous7 struct {
    ActionListener
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous7(outer *ResizeImageJPanel, base *ActionListener) *ResizeImageJPanel_Anonymous7 {
    this := &ResizeImageJPanel_Anonymous7{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous7) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.AdjustFor16AboveJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type ResizeImageJPanel_Anonymous8 struct {
    ActionListener
    Outer *ResizeImageJPanel
}

func NewResizeImageJPanel_Anonymous8(outer *ResizeImageJPanel, base *ActionListener) *ResizeImageJPanel_Anonymous8 {
    this := &ResizeImageJPanel_Anonymous8{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ResizeImageJPanel_Anonymous8) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.AdjustFor16BelowJButtonActionPerformed(evt)
        }

