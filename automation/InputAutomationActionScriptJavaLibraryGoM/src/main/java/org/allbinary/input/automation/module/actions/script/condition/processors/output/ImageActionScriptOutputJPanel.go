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

type ImageActionScriptOutputJPanel struct {
    JPanel
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    CapturedImageActionScriptOutputInterface ImageActionScriptOutputInterface
    CapturedImageActionJButton *JButton
    CapturedImageActionJDialog *JDialog
    DisplayJCheckBox *JCheckBox
    ItemTypesJList *JList
    JLabel1 *JLabel
    JScrollPane1 *JScrollPane
    OkJButton *JButton
    SaveJCheckBox *JCheckBox
    TitleJLabel *JLabel
}


func (this *ImageActionScriptOutputJPanel) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    
    
    
    
    
    
    
    
    
    
}


func NewImageActionScriptOutputJPanel(capturedImageActionScriptOutputInterface ImageActionScriptOutputInterface) *ImageActionScriptOutputJPanel {
    this := &ImageActionScriptOutputJPanel{}
    this.JPanel = *NewJPanel()
    this.initFields()
        this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.CONSTRUCTOR)
        this.InitComponents()
        this.CapturedImageActionScriptOutputInterface = capturedImageActionScriptOutputInterface
        this.Set()
    return this
}


func (this *ImageActionScriptOutputJPanel) Set() {
        this.SetImageTypeJlistModel()
        var imageTypes *ImageTypes = this.CapturedImageActionScriptOutputInterface.GetImageTypes(); _ = imageTypes
        var vector IBasicArrayList = imageTypes.GetVector(); _ = vector
        var selectedArray []int = make([]int, vector.Size()); _ = selectedArray
        var size int = vector.Size(); _ = size
        for index := int(0); index < size; index++ {
            var imageType *InputImageType = func() *InputImageType { value := any(vector.Get(index)); if value == nil { var zero *InputImageType; return zero }; return value.(*InputImageType) }(); _ = imageType
            selectedArray[Java_PostIncrement(&index)] = imageType.GetIndex()
        }
        this.ItemTypesJList.SetSelectedIndices(selectedArray)
        if this.CapturedImageActionScriptOutputInterface.IsSaved() {
            this.SaveJCheckBox.SetSelected(true)
        }
        if this.CapturedImageActionScriptOutputInterface.IsSaved() {
            this.DisplayJCheckBox.SetSelected(true)
        }
        this.CapturedImageActionScriptOutputInterface.Log()
}


func (this *ImageActionScriptOutputJPanel) Update() {
        var anyType []any = this.ItemTypesJList.GetSelectedValues(); _ = anyType
        var imageTypes *ImageTypes = ImageTypes_ValueOf(anyType); _ = imageTypes
        this.CapturedImageActionScriptOutputInterface.SetImageTypes(imageTypes)
        if this.SaveJCheckBox.IsSelected() {
            this.CapturedImageActionScriptOutputInterface.SetSaved(true)
        } else {
            this.CapturedImageActionScriptOutputInterface.SetSaved(false)
        }
        if this.DisplayJCheckBox.IsSelected() {
            this.CapturedImageActionScriptOutputInterface.SetDisplay(true)
        } else {
            this.CapturedImageActionScriptOutputInterface.SetDisplay(false)
        }
        this.CapturedImageActionScriptOutputInterface.Log()
}


func (this *ImageActionScriptOutputJPanel) SetImageTypeJlistModel() {
        var defaultListModel IDefaultListModel = NewDefaultListModel(); _ = defaultListModel
        var vector IBasicArrayList = InputImageType_GetAllAsVector(); _ = vector
        var size int = vector.Size(); _ = size
        for index := int(0); index < size; index++ {
            var imageType *InputImageType = func() *InputImageType { value := any(vector.Get(index)); if value == nil { var zero *InputImageType; return zero }; return value.(*InputImageType) }(); _ = imageType
            defaultListModel.AddElement(imageType.GetName())
        }
        this.ItemTypesJList.SetModel(defaultListModel)
}


func (this *ImageActionScriptOutputJPanel) GetCapturedImageActionJDialog() *JDialog {
        return this.CapturedImageActionJDialog
}


func (this *ImageActionScriptOutputJPanel) SetCapturedImageActionJDialog(capturedImageActionJDialog *JDialog) {
        this.CapturedImageActionJDialog = capturedImageActionJDialog
}


func (this *ImageActionScriptOutputJPanel) InitComponents() {
        this.CapturedImageActionJDialog = NewJDialog()
        this.TitleJLabel = NewJLabel()
        this.OkJButton = NewJButton()
        this.SaveJCheckBox = NewJCheckBox()
        this.DisplayJCheckBox = NewJCheckBox()
        this.JScrollPane1 = NewJScrollPane()
        this.ItemTypesJList = NewJList()
        this.CapturedImageActionJButton = NewJButton()
        this.JLabel1 = NewJLabel()
        this.CapturedImageActionJDialog.SetMinimumSize(NewDimension(250, 250))
        this.TitleJLabel.SetText("Image Output Options")
        this.OkJButton.SetText("OK")
        this.OkJButton.AddActionListener(NewImageActionScriptOutputJPanel_Anonymous1(this, NewActionListener()))
        this.SaveJCheckBox.SetText("Save To File")
        this.SaveJCheckBox.SetBorder(BorderFactory_CreateEmptyBorder(0, 0, 0, 0))
        this.SaveJCheckBox.SetMargin(NewInsets(0, 0, 0, 0))
        this.DisplayJCheckBox.SetText("Display")
        this.DisplayJCheckBox.SetBorder(BorderFactory_CreateEmptyBorder(0, 0, 0, 0))
        this.DisplayJCheckBox.SetMargin(NewInsets(0, 0, 0, 0))
        this.DisplayJCheckBox.AddActionListener(NewImageActionScriptOutputJPanel_Anonymous2(this, NewActionListener()))
        this.ItemTypesJList.SetModel(NewImageActionScriptOutputJPanel_Anonymous3(this, NewAbstractListModel()))
        this.JScrollPane1.SetViewportView(this.ItemTypesJList)
        var capturedImageActionJDialogLayout *GroupLayout = NewGroupLayout(this.CapturedImageActionJDialog.GetContentPane()); _ = capturedImageActionJDialogLayout
        this.CapturedImageActionJDialog.GetContentPane().SetLayout(capturedImageActionJDialogLayout)
        capturedImageActionJDialogLayout.SetHorizontalGroup(capturedImageActionJDialogLayout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddGroup(capturedImageActionJDialogLayout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddGap(61, 61, 61).AddComponent(this.TitleJLabel)).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddContainerGap().AddGroup(capturedImageActionJDialogLayout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(capturedImageActionJDialogLayout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddComponent(this.DisplayJCheckBox).AddComponent(this.SaveJCheckBox, GroupLayout_Alignment.TRAILING)).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddGap(84, 84, 84).AddComponent(this.OkJButton)))).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddContainerGap().AddComponent(this.JScrollPane1, GroupLayout_DEFAULT_SIZE, 216, Short_MAX_VALUE))).AddContainerGap()))
        capturedImageActionJDialogLayout.SetVerticalGroup(capturedImageActionJDialogLayout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(capturedImageActionJDialogLayout.CreateSequentialGroup().AddComponent(this.TitleJLabel).AddGap(5, 5, 5).AddComponent(this.JScrollPane1, GroupLayout_DEFAULT_SIZE, 105, Short_MAX_VALUE).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.SaveJCheckBox).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED).AddComponent(this.DisplayJCheckBox).AddGap(9, 9, 9).AddComponent(this.OkJButton).AddContainerGap()))
        this.SetMinimumSize(NewDimension(100, 0))
        this.CapturedImageActionJButton.SetText("Edit")
        this.CapturedImageActionJButton.AddActionListener(NewImageActionScriptOutputJPanel_Anonymous4(this, NewActionListener()))
        this.JLabel1.SetText("Capture Image:")
        var layout *GroupLayout = NewGroupLayout(this); _ = layout
        this.SetLayout(layout)
        layout.SetHorizontalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateSequentialGroup().AddComponent(this.JLabel1).AddPreferredGap(LayoutStyle_ComponentPlacement.RELATED, GroupLayout_DEFAULT_SIZE, Short_MAX_VALUE).AddComponent(this.CapturedImageActionJButton)))
        layout.SetVerticalGroup(layout.CreateParallelGroup(GroupLayout_Alignment.LEADING).AddGroup(layout.CreateParallelGroup(GroupLayout_Alignment.BASELINE).AddComponent(this.JLabel1).AddComponent(this.CapturedImageActionJButton)))
}


func (this *ImageActionScriptOutputJPanel) DisplayJCheckBoxActionPerformed(evt *ActionEvent) {
}


func (this *ImageActionScriptOutputJPanel) OkJButtonActionPerformed(evt *ActionEvent) {
        this.Update()
        this.GetCapturedImageActionJDialog().SetVisible(false)
}


func (this *ImageActionScriptOutputJPanel) CapturedImageActionJButtonActionPerformed(evt *ActionEvent) {
        this.GetCapturedImageActionJDialog().SetVisible(true)
}

// Java anonymous class body: new ActionListener() { ... }
type ImageActionScriptOutputJPanel_Anonymous1 struct {
    ActionListener
    Outer *ImageActionScriptOutputJPanel
}

func NewImageActionScriptOutputJPanel_Anonymous1(outer *ImageActionScriptOutputJPanel, base *ActionListener) *ImageActionScriptOutputJPanel_Anonymous1 {
    this := &ImageActionScriptOutputJPanel_Anonymous1{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ImageActionScriptOutputJPanel_Anonymous1) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.OkJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type ImageActionScriptOutputJPanel_Anonymous2 struct {
    ActionListener
    Outer *ImageActionScriptOutputJPanel
}

func NewImageActionScriptOutputJPanel_Anonymous2(outer *ImageActionScriptOutputJPanel, base *ActionListener) *ImageActionScriptOutputJPanel_Anonymous2 {
    this := &ImageActionScriptOutputJPanel_Anonymous2{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ImageActionScriptOutputJPanel_Anonymous2) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.DisplayJCheckBoxActionPerformed(evt)
        }

// Java anonymous class body: new AbstractListModel() { ... }
type ImageActionScriptOutputJPanel_Anonymous3 struct {
    AbstractListModel
    Outer *ImageActionScriptOutputJPanel
    jfield_strings []string
}

func NewImageActionScriptOutputJPanel_Anonymous3(outer *ImageActionScriptOutputJPanel, base *AbstractListModel) *ImageActionScriptOutputJPanel_Anonymous3 {
    this := &ImageActionScriptOutputJPanel_Anonymous3{}
    this.AbstractListModel = *base
    this.Outer = outer
    this.jfield_strings = []string{"Item 1", "Item 2", "Item 3", "Item 4", "Item 5"}
    return this
}

        func (jself *ImageActionScriptOutputJPanel_Anonymous3) GetSize() int {
            this := jself.Outer
            _ = this
            jfield_strings := jself.jfield_strings
            _ = jfield_strings
                return len(jfield_strings)
        }

        func (jself *ImageActionScriptOutputJPanel_Anonymous3) GetElementAt(i int) any {
            this := jself.Outer
            _ = this
            jfield_strings := jself.jfield_strings
            _ = jfield_strings
                return jfield_strings[i]
        }

// Java anonymous class body: new ActionListener() { ... }
type ImageActionScriptOutputJPanel_Anonymous4 struct {
    ActionListener
    Outer *ImageActionScriptOutputJPanel
}

func NewImageActionScriptOutputJPanel_Anonymous4(outer *ImageActionScriptOutputJPanel, base *ActionListener) *ImageActionScriptOutputJPanel_Anonymous4 {
    this := &ImageActionScriptOutputJPanel_Anonymous4{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *ImageActionScriptOutputJPanel_Anonymous4) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.CapturedImageActionJButtonActionPerformed(evt)
        }

