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

type MyFrame struct {
    JFrame
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    GuiLog *GuiLog
    XslHelper *XslHelper
    JAVA_TEMPLATE string
    SAVEEXTENSION string
    JAVAEXTENSION string
    FileJDialog *FileJDialog
    RotateJDialog *RotateJDialog
    AnimateJButton *JButton
    AutoDamageJMenuItem *JMenuItem
    AutoExplodeJMenuItem *JMenuItem
    AutoGrowJMenuItem *JMenuItem
    AutoRotateGenerationJMenuItem *JMenuItem
    AutoSheildMenuItem *JMenuItem
    AutoShrinkJMenuItem *JMenuItem
    CenterJMenuItem *JMenuItem
    CopyJMenuItem1 *JMenuItem
    ExitJMenuItem *JMenuItem
    ExplodeAllJMenuItem *JMenuItem
    ExportJMenuItem1 *JMenuItem
    FileJMenu *JMenu
    FrameJMenu *JMenu
    GenerateJMenu *JMenu
    InsertAfterJMenuItem *JMenuItem
    InsertBeforeJMenuItem *JMenuItem
    JButton1 *JButton
    JButton2 *JButton
    JButton3 *JButton
    JButton4 *JButton
    JButton41 *JButton
    JButton5 *JButton
    JMenu1 *JMenu
    JMenuItem1 *JMenuItem
    JPanel1 *JPanel
    JTabbedPane *JTabbedPane
    JToolBar1 *JToolBar
    MainJPanel *JPanel
    MenuJMenuBar *JMenuBar
    NewJMenuItem *JMenuItem
    NextFrameJMenuItem *JMenuItem
    ObjectJMenu *JMenu
    OpenJButton *JButton
    OpenJMenuItem *JMenuItem
    PlayJButton *JButton
    PreviousFrameJMenuItem *JMenuItem
    RemoveJMenuItem *JMenuItem
    SaveAsJMenuItem *JMenuItem
    SaveJButton *JButton
    SaveJMenuItem *JMenuItem
    StatusJPanel *JPanel
    StopJjButton *JButton
    ViewJMenu *JMenu
    ZoomInJMenuItem *JMenuItem
    ZoomOutJMenuItem *JMenuItem
}

// Implements FileJDialogListenerInterface, HashMapJDialogListenerInterface, *KeyListener

var MyFrame_MAXWORKAREAS int = 10
var MyFrame_NumberOfWorkAreas int = 0
var MyFrame_PATH string = "G:/mnt/bc/mydev/work/graphics/AllBinaryGraphicsJavaApplication"
var MyFrame_SAVE_PATH string = MyFrame_PATH + "/save"
var MyFrame_TEMPLATE_EXPORT_PATH string = MyFrame_PATH + "/templates/export"
var MyFrame_StatusJLabel *JLabel

func (this *MyFrame) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.GuiLog = GuiLog_GetInstance()
    this.XslHelper = XslHelper_GetInstance()
    this.JAVA_TEMPLATE = "svgExport.xsl"
    this.SAVEEXTENSION = ".gxml"
    this.JAVAEXTENSION = ".javax"
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}


func NewMyFrame() *MyFrame {
    this := &MyFrame{}
    this.JFrame = *NewJFrame()
    this.initFields()
        this.InitComponents()
        this.SetSize(NewDimension(550, 400))
        this.MainJPanel.SetSize(NewDimension(550, 400))
        this.JTabbedPane.SetSize(NewDimension(550, 400))
        this.FileJDialog = NewFileJDialog()
        this.FileJDialog.AddFinishedListener(this)
        this.RotateJDialog = NewRotateJDialog(this, false)
    return this
}


func (this *MyFrame) InitComponents() {
        this.JToolBar1 = NewJToolBar()
        this.JButton2 = NewJButton()
        this.SaveJButton = NewJButton()
        this.JButton1 = NewJButton()
        this.OpenJButton = NewJButton()
        this.JButton3 = NewJButton()
        this.JButton4 = NewJButton()
        this.JButton41 = NewJButton()
        this.JButton5 = NewJButton()
        this.AnimateJButton = NewJButton()
        this.PlayJButton = NewJButton()
        this.StopJjButton = NewJButton()
        this.JPanel1 = NewJPanel()
        this.MainJPanel = NewJPanel()
        this.JTabbedPane = NewJTabbedPane()
        this.StatusJPanel = NewJPanel()
        MyFrame_StatusJLabel = NewJLabel()
        this.MenuJMenuBar = NewJMenuBar()
        this.FileJMenu = NewJMenu()
        this.NewJMenuItem = NewJMenuItem()
        this.OpenJMenuItem = NewJMenuItem()
        this.SaveJMenuItem = NewJMenuItem()
        this.SaveAsJMenuItem = NewJMenuItem()
        this.ExportJMenuItem1 = NewJMenuItem()
        this.ExitJMenuItem = NewJMenuItem()
        this.ViewJMenu = NewJMenu()
        this.ZoomInJMenuItem = NewJMenuItem()
        this.ZoomOutJMenuItem = NewJMenuItem()
        this.ObjectJMenu = NewJMenu()
        this.ExplodeAllJMenuItem = NewJMenuItem()
        this.FrameJMenu = NewJMenu()
        this.PreviousFrameJMenuItem = NewJMenuItem()
        this.NextFrameJMenuItem = NewJMenuItem()
        this.RemoveJMenuItem = NewJMenuItem()
        this.CopyJMenuItem1 = NewJMenuItem()
        this.InsertAfterJMenuItem = NewJMenuItem()
        this.InsertBeforeJMenuItem = NewJMenuItem()
        this.GenerateJMenu = NewJMenu()
        this.CenterJMenuItem = NewJMenuItem()
        this.AutoDamageJMenuItem = NewJMenuItem()
        this.AutoExplodeJMenuItem = NewJMenuItem()
        this.AutoGrowJMenuItem = NewJMenuItem()
        this.JMenuItem1 = NewJMenuItem()
        this.AutoRotateGenerationJMenuItem = NewJMenuItem()
        this.AutoSheildMenuItem = NewJMenuItem()
        this.AutoShrinkJMenuItem = NewJMenuItem()
        this.JMenu1 = NewJMenu()
        this.AddWindowListener(NewMyFrame_Anonymous1(this, NewWindowAdapter()))
        this.JButton2.SetText("New")
        this.JButton2.AddActionListener(NewMyFrame_Anonymous2(this, NewActionListener()))
        this.JToolBar1.Add(this.JButton2)
        this.SaveJButton.SetText("Save")
        this.SaveJButton.AddActionListener(NewMyFrame_Anonymous3(this, NewActionListener()))
        this.JToolBar1.Add(this.SaveJButton)
        this.JButton1.SetText("Export")
        this.JButton1.AddActionListener(NewMyFrame_Anonymous4(this, NewActionListener()))
        this.JToolBar1.Add(this.JButton1)
        this.OpenJButton.SetText("Open")
        this.OpenJButton.AddActionListener(NewMyFrame_Anonymous5(this, NewActionListener()))
        this.JToolBar1.Add(this.OpenJButton)
        this.JButton3.SetText("Copy")
        this.JToolBar1.Add(this.JButton3)
        this.JButton4.SetText("Insert Before")
        this.JToolBar1.Add(this.JButton4)
        this.JButton41.SetText("Insert After")
        this.JToolBar1.Add(this.JButton41)
        this.JButton5.SetText("Delete")
        this.JToolBar1.Add(this.JButton5)
        this.AnimateJButton.SetText("AnimateEdit")
        this.JToolBar1.Add(this.AnimateJButton)
        this.PlayJButton.SetText("Play")
        this.PlayJButton.AddMouseListener(NewMyFrame_Anonymous6(this, NewMouseAdapter()))
        this.JToolBar1.Add(this.PlayJButton)
        this.StopJjButton.SetText("Stop")
        this.StopJjButton.AddMouseListener(NewMyFrame_Anonymous7(this, NewMouseAdapter()))
        this.JToolBar1.Add(this.StopJjButton)
        this.GetContentPane().Add(this.JToolBar1, BorderLayout_NORTH)
        this.JPanel1.SetLayout(NewGridLayout(1, 0))
        this.MainJPanel.SetLayout(NewGridLayout(1, 0))
        this.JTabbedPane.SetMinimumSize(NewDimension(550, 400))
        this.JTabbedPane.AddChangeListener(NewMyFrame_Anonymous8(this, NewChangeListener()))
        this.MainJPanel.Add(this.JTabbedPane)
        this.JPanel1.Add(this.MainJPanel)
        this.GetContentPane().Add(this.JPanel1, BorderLayout_CENTER)
        this.StatusJPanel.SetLayout(NewGridLayout(1, 0))
        MyFrame_StatusJLabel.SetText("Status Bar")
        this.StatusJPanel.Add(MyFrame_StatusJLabel)
        this.GetContentPane().Add(this.StatusJPanel, BorderLayout_SOUTH)
        this.FileJMenu.SetText("File")
        this.FileJMenu.AddActionListener(NewMyFrame_Anonymous9(this, NewActionListener()))
        this.NewJMenuItem.SetText("New")
        this.NewJMenuItem.AddActionListener(NewMyFrame_Anonymous10(this, NewActionListener()))
        this.FileJMenu.Add(this.NewJMenuItem)
        this.OpenJMenuItem.SetText("Open")
        this.OpenJMenuItem.AddActionListener(NewMyFrame_Anonymous11(this, NewActionListener()))
        this.FileJMenu.Add(this.OpenJMenuItem)
        this.SaveJMenuItem.SetText("Save")
        this.SaveJMenuItem.AddMouseListener(NewMyFrame_Anonymous12(this, NewMouseAdapter()))
        this.FileJMenu.Add(this.SaveJMenuItem)
        this.SaveAsJMenuItem.SetText("SaveAs")
        this.FileJMenu.Add(this.SaveAsJMenuItem)
        this.ExportJMenuItem1.SetText("Export")
        this.ExportJMenuItem1.AddActionListener(NewMyFrame_Anonymous13(this, NewActionListener()))
        this.FileJMenu.Add(this.ExportJMenuItem1)
        this.ExitJMenuItem.SetText("Exit")
        this.ExitJMenuItem.AddActionListener(NewMyFrame_Anonymous14(this, NewActionListener()))
        this.FileJMenu.Add(this.ExitJMenuItem)
        this.MenuJMenuBar.Add(this.FileJMenu)
        this.ViewJMenu.SetText("View")
        this.ZoomInJMenuItem.SetText("Zoom In")
        this.ZoomInJMenuItem.AddMouseListener(NewMyFrame_Anonymous15(this, NewMouseAdapter()))
        this.ViewJMenu.Add(this.ZoomInJMenuItem)
        this.ZoomOutJMenuItem.SetText("Zoom Out")
        this.ZoomOutJMenuItem.AddMouseListener(NewMyFrame_Anonymous16(this, NewMouseAdapter()))
        this.ViewJMenu.Add(this.ZoomOutJMenuItem)
        this.MenuJMenuBar.Add(this.ViewJMenu)
        this.ObjectJMenu.SetText("Objects")
        this.ExplodeAllJMenuItem.SetText("Explode All")
        this.ExplodeAllJMenuItem.AddMouseListener(NewMyFrame_Anonymous17(this, NewMouseAdapter()))
        this.ObjectJMenu.Add(this.ExplodeAllJMenuItem)
        this.MenuJMenuBar.Add(this.ObjectJMenu)
        this.FrameJMenu.SetText("Frame")
        this.FrameJMenu.AddActionListener(NewMyFrame_Anonymous18(this, NewActionListener()))
        this.PreviousFrameJMenuItem.SetText("Previous")
        this.FrameJMenu.Add(this.PreviousFrameJMenuItem)
        this.NextFrameJMenuItem.SetText(CommonLabels_GetInstance().NEXT)
        this.FrameJMenu.Add(this.NextFrameJMenuItem)
        this.RemoveJMenuItem.SetText("Remove")
        this.FrameJMenu.Add(this.RemoveJMenuItem)
        this.CopyJMenuItem1.SetText("Copy")
        this.FrameJMenu.Add(this.CopyJMenuItem1)
        this.InsertAfterJMenuItem.SetText("Ins After")
        this.FrameJMenu.Add(this.InsertAfterJMenuItem)
        this.InsertBeforeJMenuItem.SetText("Ins Before")
        this.FrameJMenu.Add(this.InsertBeforeJMenuItem)
        this.MenuJMenuBar.Add(this.FrameJMenu)
        this.GenerateJMenu.SetText("Generate")
        this.CenterJMenuItem.SetText("Center")
        this.CenterJMenuItem.AddActionListener(NewMyFrame_Anonymous19(this, NewActionListener()))
        this.GenerateJMenu.Add(this.CenterJMenuItem)
        this.AutoDamageJMenuItem.SetText("Damage")
        this.GenerateJMenu.Add(this.AutoDamageJMenuItem)
        this.AutoExplodeJMenuItem.SetText("Explode")
        this.AutoExplodeJMenuItem.AddMouseListener(NewMyFrame_Anonymous20(this, NewMouseAdapter()))
        this.GenerateJMenu.Add(this.AutoExplodeJMenuItem)
        this.AutoGrowJMenuItem.SetText("Grow")
        this.GenerateJMenu.Add(this.AutoGrowJMenuItem)
        this.JMenuItem1.SetText("Mirror")
        this.JMenuItem1.AddActionListener(NewMyFrame_Anonymous21(this, NewActionListener()))
        this.GenerateJMenu.Add(this.JMenuItem1)
        this.AutoRotateGenerationJMenuItem.SetText("Rotate")
        this.AutoRotateGenerationJMenuItem.AddMouseListener(NewMyFrame_Anonymous22(this, NewMouseAdapter()))
        this.GenerateJMenu.Add(this.AutoRotateGenerationJMenuItem)
        this.AutoSheildMenuItem.SetText("Shield")
        this.GenerateJMenu.Add(this.AutoSheildMenuItem)
        this.AutoShrinkJMenuItem.SetText("Shrink")
        this.GenerateJMenu.Add(this.AutoShrinkJMenuItem)
        this.MenuJMenuBar.Add(this.GenerateJMenu)
        this.JMenu1.SetText("Help")
        this.MenuJMenuBar.Add(this.JMenu1)
        this.SetJMenuBar(this.MenuJMenuBar)
        this.Pack()
}


func (this *MyFrame) ExplodeAllJMenuItemMousePressed(evt *MouseEvent) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "explodeAllJMenuItemMousePressed", e)
                }
            }()
            MyCanvasEventService_Fire(NewMyCanvasEvent(func() any { value := any(NewMyCanvasEventSource(MyCanvasEventService_EXPLODE, nil)); if value == nil { var zero any; return zero }; return value.(any) }()))
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) AutoExplodeJMenuItemMousePressed(evt *MouseEvent) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "autoExplodeJMenuItemMousePressed", e)
                }
            }()
            MyCanvasEventService_Fire(NewMyCanvasEvent(func() any { value := any(NewMyCanvasEventSource(MyCanvasEventService_AUTOEXPLODE, nil)); if value == nil { var zero any; return zero }; return value.(any) }()))
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) StopJjButtonMousePressed(evt *MouseEvent) {
        this.GetSelectedWorkArea().Stop()
}


func (this *MyFrame) PlayJButtonMousePressed(evt *MouseEvent) {
        this.GetSelectedWorkArea().Play()
}


func (this *MyFrame) AutoRotateGenerationJMenuItemMousePressed(evt *MouseEvent) {
        this.RotateJDialog.SetVisible(true)
}


func (this *MyFrame) ZoomOutJMenuItemMousePressed(evt *MouseEvent) {
        this.GetSelectedWorkArea().ChangeZoom(-1)
}


func (this *MyFrame) ZoomInJMenuItemMousePressed(evt *MouseEvent) {
        this.GetSelectedWorkArea().ChangeZoom(1)
}


func (this *MyFrame) OpenJMenuItemActionPerformed(evt *ActionEvent) {
        this.OpenGraphics()
}


func (this *MyFrame) ExportJMenuItem1ActionPerformed(evt *ActionEvent) {
        this.Export()
}


func (this *MyFrame) SaveJMenuItemMousePressed(evt *MouseEvent) {
        this.Save()
}


func (this *MyFrame) JTabbedPaneStateChanged(evt *ChangeEvent) {
        this.UpdateSelectedWorkArea()
}


func (this *MyFrame) FrameJMenuActionPerformed(evt *ActionEvent) {
}


func (this *MyFrame) ExitJMenuItemActionPerformed(evt *ActionEvent) {
        os.Exit(0)
}


func (this *MyFrame) NewJMenuItemActionPerformed(evt *ActionEvent) {
        this.NewGraphics()
}


func (this *MyFrame) FileJMenuActionPerformed(evt *ActionEvent) {
}


func (this *MyFrame) ExitForm(evt *WindowEvent) {
        os.Exit(0)
}


func (this *MyFrame) OpenJButtonActionPerformed(evt *ActionEvent) {
        this.OpenGraphics()
}


func (this *MyFrame) JButton2ActionPerformed(evt *ActionEvent) {
        this.NewGraphics()
}


func (this *MyFrame) CenterJMenuItemActionPerformed(evt *ActionEvent) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "centerJMenuItemActionPerformed", e)
                }
            }()
            MyCanvasEventService_Fire(NewMyCanvasEvent(func() any { value := any(NewMyCanvasEventSource(MyCanvasEventService_CENTER, nil)); if value == nil { var zero any; return zero }; return value.(any) }()))
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) SaveJButtonActionPerformed(evt *ActionEvent) {
        this.Save()
}


func (this *MyFrame) JButton1ActionPerformed(evt *ActionEvent) {
        this.Export()
}


func (this *MyFrame) JMenuItem1ActionPerformed(evt *ActionEvent) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "centerJMenuItemActionPerformed", e)
                }
            }()
            this.GetSelectedWorkArea().AutoMirror()
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) OnFiles(files []*File) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, "onFiles", e)
                }
            }()
            this.LogUtil.PutF("Reading: " + fmt.Sprint(files), this, "onFiles")
            for index := int(0); index < len(files); index++ {
                var document Document = DomHelper_GetInstance().CreateDocument(files[index]); _ = document
                var workAreaJPanel *WorkAreaJPanel = NewWorkAreaJPanel(NewWorkAreaDom(document), this.GetSize()); _ = workAreaJPanel
                workAreaJPanel.SetLayout(NewGridLayout(1, 1))
                this.Add(func() WorkAreaJPanelInterface { value := any(workAreaJPanel); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }())
            }
            this.FileJDialog.SetVisible(false)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) NewGraphics() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if LOGGING_Contains(LOGGING_MENUEVENT) {
                this.GuiLog.Put(this.CommonStrings.EXCEPTION, this, "newJMenuItemActionPerformed", e)
            }
                }
            }()
            var newName string = "graphic" + fmt.Sprint(MyFrame_NumberOfWorkAreas); _ = newName
            var dim *Dimension = this.GetSize(); _ = dim
            var newDialog *NewWorkAreaJDialog = NewNewWorkAreaJDialog(this, false, dim, newName); _ = newDialog
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) OpenGraphics() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if LOGGING_Contains(LOGGING_MENUEVENT) {
                this.GuiLog.Put(this.CommonStrings.EXCEPTION, this, "open", e)
            }
                }
            }()
            this.LogUtil.PutF("Starting", this, "openImageJMenuItemActionPerformed")
            this.FileJDialog.SetVisible(true)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) Export() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if LOGGING_Contains(LOGGING_MENUEVENT) {
                this.GuiLog.Put(this.CommonStrings.EXCEPTION, this, "export", e)
            }
                }
            }()
            var workAreaJPanel WorkAreaJPanelInterface = func() WorkAreaJPanelInterface { value := any(this.JTabbedPane.GetSelectedComponent()); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }(); _ = workAreaJPanel
            var file *File = NewFile(MyFrame_SAVE_PATH + "/" + workAreaJPanel.GetName() + this.JAVAEXTENSION); _ = file
            var document Document = workAreaJPanel.ToDocument(); _ = document
            this.LogUtil.PutF("Export: " + DomHelper_GetInstance().ToString(document), this, "exportJMenuItem1ActionPerformed")
            this.XslHelper.Export(file, MyFrame_TEMPLATE_EXPORT_PATH + "/" + this.JAVA_TEMPLATE, document)
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) Save() {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if LOGGING_Contains(LOGGING_MENUEVENT) {
                this.GuiLog.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.SAVE, e)
            }
                }
            }()
            var workAreaJPanel WorkAreaJPanelInterface = func() WorkAreaJPanelInterface { value := any(this.JTabbedPane.GetSelectedComponent()); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }(); _ = workAreaJPanel
            DomHelper_GetInstance().Save(NewFile(MyFrame_SAVE_PATH + "/" + workAreaJPanel.GetName() + this.SAVEEXTENSION), workAreaJPanel.ToDocument())
            return
        }(); tryControl1 == 1 {
            return
        }
}


// throws Exception
func (this *MyFrame) OnHashMap(hashMap *HashMap) {
        var angleIncrementInteger int = func() int { value := any(hashMap.Get(int(0))); if value == nil { var zero int; return zero }; return value.(int) }(); _ = angleIncrementInteger
        var totalRotationInteger int = func() int { value := any(hashMap.Get(int(1))); if value == nil { var zero int; return zero }; return value.(int) }(); _ = totalRotationInteger
        this.GetSelectedWorkArea().AutoRotate(int(angleIncrementInteger), int(totalRotationInteger))
}


func (this *MyFrame) GetSelectedWorkArea() WorkAreaJPanelInterface {
        return func() WorkAreaJPanelInterface { value := any(this.JTabbedPane.GetSelectedComponent()); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }()
}


func (this *MyFrame) UpdateSelectedWorkArea() {
        var numberOfTabs int = this.JTabbedPane.GetTabCount(); _ = numberOfTabs
        for index := int(0); index < numberOfTabs; index++ {
            var workAreaJPanel WorkAreaJPanelInterface = func() WorkAreaJPanelInterface { value := any(this.JTabbedPane.GetComponentAt(index)); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }(); _ = workAreaJPanel
            workAreaJPanel.Deselect()
        }
        var workAreaJPanel WorkAreaJPanelInterface = func() WorkAreaJPanelInterface { value := any(this.JTabbedPane.GetSelectedComponent()); if value == nil { var zero WorkAreaJPanelInterface; return zero }; return value.(WorkAreaJPanelInterface) }(); _ = workAreaJPanel
        if workAreaJPanel != nil {
            workAreaJPanel.Select()
        }
}


// throws Exception
func (this *MyFrame) Add(newCanvasInterface WorkAreaJPanelInterface) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if LOGGING_Contains(LOGGING_GRAPHICSCREATION) {
                this.GuiLog.Put(this.CommonStrings.EXCEPTION, this, "addNewCanvas", e)
            }
                }
            }()
            MyFrame_NumberOfWorkAreas++
            if MyFrame_NumberOfWorkAreas == MyFrame_MAXWORKAREAS {
                panic(errors.New(fmt.Sprint()))
            }
            this.JTabbedPane.AddTab(newCanvasInterface.GetName(), func() *JPanel { value := any(newCanvasInterface); if value == nil { var zero *JPanel; return zero }; return value.(*JPanel) }())
            this.JTabbedPane.SetSelectedComponent(func() *JPanel { value := any(newCanvasInterface); if value == nil { var zero *JPanel; return zero }; return value.(*JPanel) }())
            var animationThread IThread = NewThread(func() Runnable { value := any(newCanvasInterface); if value == nil { var zero Runnable; return zero }; return value.(Runnable) }()); _ = animationThread
            animationThread.Start()
            this.UpdateSelectedWorkArea()
            return
        }(); tryControl1 == 1 {
            return
        }
}


func (this *MyFrame) KeyPressed(keyEvent *KeyEvent) {
        this.GetSelectedWorkArea().KeyPressed(keyEvent)
}


func (this *MyFrame) KeyReleased(keyEvent *KeyEvent) {
}


func (this *MyFrame) KeyTyped(keyEvent *KeyEvent) {
}


func MyFrame_Main(args []string) {
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var logUtil *LogUtil = LogUtil_GetInstance(); _ = logUtil
            logUtil.Put(CommonStrings_GetInstance().EXCEPTION, nil, "main", e)
                }
            }()
            AngleFactory_GetInstance()
            SmallIntegerSingletonFactory_GetInstance().Init()
            NewMyFrame().Show()
            return
        }(); tryControl1 == 1 {
            return
        }
}

// Java anonymous class body: new WindowAdapter() { ... }
type MyFrame_Anonymous1 struct {
    WindowAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous1(outer *MyFrame, base *WindowAdapter) *MyFrame_Anonymous1 {
    this := &MyFrame_Anonymous1{}
    this.WindowAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous1) WindowClosing(evt *WindowEvent) {
            this := jself.Outer
            _ = this
                this.ExitForm(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous2 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous2(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous2 {
    this := &MyFrame_Anonymous2{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous2) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.JButton2ActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous3 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous3(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous3 {
    this := &MyFrame_Anonymous3{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous3) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.SaveJButtonActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous4 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous4(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous4 {
    this := &MyFrame_Anonymous4{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous4) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.JButton1ActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous5 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous5(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous5 {
    this := &MyFrame_Anonymous5{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous5) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.OpenJButtonActionPerformed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous6 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous6(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous6 {
    this := &MyFrame_Anonymous6{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous6) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.PlayJButtonMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous7 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous7(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous7 {
    this := &MyFrame_Anonymous7{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous7) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.StopJjButtonMousePressed(evt)
        }

// Java anonymous class body: new ChangeListener() { ... }
type MyFrame_Anonymous8 struct {
    ChangeListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous8(outer *MyFrame, base *ChangeListener) *MyFrame_Anonymous8 {
    this := &MyFrame_Anonymous8{}
    this.ChangeListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous8) StateChanged(evt *ChangeEvent) {
            this := jself.Outer
            _ = this
                this.JTabbedPaneStateChanged(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous9 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous9(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous9 {
    this := &MyFrame_Anonymous9{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous9) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.FileJMenuActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous10 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous10(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous10 {
    this := &MyFrame_Anonymous10{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous10) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.NewJMenuItemActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous11 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous11(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous11 {
    this := &MyFrame_Anonymous11{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous11) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.OpenJMenuItemActionPerformed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous12 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous12(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous12 {
    this := &MyFrame_Anonymous12{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous12) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.SaveJMenuItemMousePressed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous13 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous13(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous13 {
    this := &MyFrame_Anonymous13{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous13) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.ExportJMenuItem1ActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous14 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous14(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous14 {
    this := &MyFrame_Anonymous14{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous14) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.ExitJMenuItemActionPerformed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous15 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous15(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous15 {
    this := &MyFrame_Anonymous15{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous15) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.ZoomInJMenuItemMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous16 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous16(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous16 {
    this := &MyFrame_Anonymous16{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous16) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.ZoomOutJMenuItemMousePressed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous17 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous17(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous17 {
    this := &MyFrame_Anonymous17{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous17) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.ExplodeAllJMenuItemMousePressed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous18 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous18(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous18 {
    this := &MyFrame_Anonymous18{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous18) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.FrameJMenuActionPerformed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous19 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous19(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous19 {
    this := &MyFrame_Anonymous19{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous19) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.CenterJMenuItemActionPerformed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous20 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous20(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous20 {
    this := &MyFrame_Anonymous20{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous20) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.AutoExplodeJMenuItemMousePressed(evt)
        }

// Java anonymous class body: new ActionListener() { ... }
type MyFrame_Anonymous21 struct {
    ActionListener
    Outer *MyFrame
}

func NewMyFrame_Anonymous21(outer *MyFrame, base *ActionListener) *MyFrame_Anonymous21 {
    this := &MyFrame_Anonymous21{}
    this.ActionListener = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous21) ActionPerformed(evt *ActionEvent) {
            this := jself.Outer
            _ = this
                this.JMenuItem1ActionPerformed(evt)
        }

// Java anonymous class body: new MouseAdapter() { ... }
type MyFrame_Anonymous22 struct {
    MouseAdapter
    Outer *MyFrame
}

func NewMyFrame_Anonymous22(outer *MyFrame, base *MouseAdapter) *MyFrame_Anonymous22 {
    this := &MyFrame_Anonymous22{}
    this.MouseAdapter = *base
    this.Outer = outer
    return this
}

        func (jself *MyFrame_Anonymous22) MousePressed(evt *MouseEvent) {
            this := jself.Outer
            _ = this
                this.AutoRotateGenerationJMenuItemMousePressed(evt)
        }

