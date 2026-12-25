package gui

import (
	"fmt"
	"strings"
	"time"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"
	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
)

type fileNode struct {
	name     string
	index    int
	size     int64
	isDir    bool
	children []*fileNode
	check    *gtk.CheckButton
}

type fileSelection struct {
	root     *fileNode
	leaves   []*fileNode
	initial  map[int]bool
	updating bool
	summary  *gtk.Label
	apply    *gtk.Button
}

func buildFileTree(folderName string, files []downloadmanager.TorrentFile) *fileNode {
	root := &fileNode{name: folderName, isDir: true}

	for _, file := range files {
		parts := strings.Split(file.Path, "/")
		parent := root

		for _, part := range parts[:len(parts)-1] {
			parent = parent.directory(part)
		}

		parent.children = append(parent.children, &fileNode{name: parts[len(parts)-1], index: file.Index, size: file.Size})
	}

	root.sumSizes()

	return root
}

func (n *fileNode) directory(name string) *fileNode {
	for _, child := range n.children {
		if child.isDir && child.name == name {
			return child
		}
	}

	child := &fileNode{name: name, isDir: true}
	n.children = append(n.children, child)

	return child
}

func (n *fileNode) sumSizes() int64 {
	if !n.isDir {
		return n.size
	}

	n.size = 0

	for _, child := range n.children {
		n.size += child.sumSizes()
	}

	return n.size
}

func (s *fileSelection) build(container *gtk.Box, folderName string, files []downloadmanager.TorrentFile) {
	s.root = buildFileTree(folderName, files)
	s.initial = make(map[int]bool, len(files))

	for _, file := range files {
		s.initial[file.Index] = file.Selected
	}

	s.updating = true

	if len(files) == 1 && files[0].Path == folderName {
		for index, child := range s.root.children {
			container.Append(s.buildNode(child, index == len(s.root.children)-1))
		}
	} else {
		container.Append(s.buildNode(s.root, true))
	}

	syncNode(s.root)
	s.updating = false

	s.updateSummary()
}

func (s *fileSelection) buildNode(node *fileNode, isLast bool) gtk.Widgetter {
	node.check = gtk.NewCheckButton()
	node.check.SetVAlign(gtk.AlignCenter)

	name := gtk.NewLabel(node.name)
	name.SetXAlign(0)
	name.SetHExpand(true)
	name.SetEllipsize(pango.EllipsizeMiddle)
	name.SetTooltipText(node.name)

	size := gtk.NewLabel(formatBytes(node.size))
	size.SetXAlign(1)
	size.SetHAlign(gtk.AlignEnd)
	size.SetSingleLineMode(true)
	size.SetTooltipText(formatBytes(node.size))
	size.SetHExpand(false)
	size.AddCSSClass("file-size")

	row := gtk.NewBox(gtk.OrientationHorizontal, 8)
	row.AddCSSClass("file-row")
	row.Append(node.check)
	row.Append(name)
	row.Append(size)

	var content gtk.Widgetter

	if node.isDir {
		node.check.ConnectToggled(func() { s.onToggled(node) })

		children := gtk.NewBox(gtk.OrientationVertical, 0)

		for index, child := range node.children {
			children.Append(s.buildNode(child, index == len(node.children)-1))
		}

		expander := gtk.NewExpander("")
		expander.SetLabelWidget(row)
		expander.SetChild(children)
		expander.SetHExpand(true)

		if node == s.root {
			expander.SetExpanded(true)
			return expander
		}

		content = expander
	} else {
		node.check.SetActive(s.initial[node.index])
		node.check.ConnectToggled(func() { s.onToggled(node) })
		s.leaves = append(s.leaves, node)

		row.SetMarginStart(20)
		row.SetHExpand(true)

		content = row
	}

	wrapper := gtk.NewBox(gtk.OrientationHorizontal, 0)
	wrapper.Append(newTreeBranch(isLast))
	wrapper.Append(content)

	return wrapper
}

func (s *fileSelection) onToggled(node *fileNode) {
	if s.updating {
		return
	}

	s.updating = true

	if node.isDir {
		setLeaves(node, node.check.Active())
	}

	syncNode(s.root)
	s.updating = false

	s.updateSummary()
}

func (s *fileSelection) setAll(active bool) {
	if s.root == nil {
		return
	}

	s.updating = true
	setLeaves(s.root, active)
	syncNode(s.root)
	s.updating = false

	s.updateSummary()
}

func setLeaves(node *fileNode, active bool) {
	if !node.isDir {
		node.check.SetActive(active)
		return
	}

	for _, child := range node.children {
		setLeaves(child, active)
	}
}

// syncNode recomputes every folder checkbox from its leaves
func syncNode(node *fileNode) (selected, total int) {
	if !node.isDir {
		if node.check.Active() {
			return 1, 1
		}

		return 0, 1
	}

	for _, child := range node.children {
		childSelected, childTotal := syncNode(child)
		selected += childSelected
		total += childTotal
	}

	if node.check != nil {
		node.check.SetActive(total > 0 && selected == total)
		node.check.SetInconsistent(selected > 0 && selected < total)
	}

	return selected, total
}

func (s *fileSelection) updateSummary() {
	var count int
	var size int64

	for _, leaf := range s.leaves {
		if leaf.check.Active() {
			count++
			size += leaf.size
		}
	}

	s.summary.SetText(fmt.Sprintf("%d of %d files selected  ·  %s", count, len(s.leaves), formatBytes(size)))
	s.apply.SetSensitive(count > 0)
}

func (s *fileSelection) selectedIndexes() []int {
	var indexes []int

	for _, leaf := range s.leaves {
		if leaf.check.Active() {
			indexes = append(indexes, leaf.index)
		}
	}

	return indexes
}

func (w *mainWindow) promptTorrentFiles(torrentID int64) {
	w.window.Present()
	showTorrentFilesDialog(w.window, torrentID, true, w.h, w.status)
}

func showTorrentFilesDialog(parent *gtk.ApplicationWindow, torrentID int64, startAfterApply bool, h *Dependencies, status *statusBar) {
	dialog, content := newDialogWindow(parent, "Select files", 800)
	dialog.SetDefaultSize(800, 750)
	dialogStatus := newStatusBar()

	applyLabel, doneMessage := "Apply", "File selection updated"
	if startAfterApply {
		applyLabel, doneMessage = "Start download", "Download started"
	}

	selection := &fileSelection{summary: gtk.NewLabel(""), apply: gtk.NewButtonWithLabel(applyLabel)}
	selection.summary.SetXAlign(0)
	selection.summary.AddCSSClass("dim-label")
	selection.apply.AddCSSClass("primary-action")
	selection.apply.SetSensitive(false)

	cancelButton := gtk.NewButtonWithLabel("Cancel")
	cancelButton.AddCSSClass("tonal-action")
	cancelButton.ConnectClicked(dialog.Close)

	selectAllButton := gtk.NewButtonWithLabel("Select all")
	selectAllButton.AddCSSClass("tonal-action")
	selectAllButton.ConnectClicked(func() { selection.setAll(true) })

	selectNoneButton := gtk.NewButtonWithLabel("Select none")
	selectNoneButton.AddCSSClass("tonal-action")
	selectNoneButton.ConnectClicked(func() { selection.setAll(false) })

	toolbar := gtk.NewBox(gtk.OrientationHorizontal, 8)
	toolbar.Append(selectAllButton)
	toolbar.Append(selectNoneButton)

	list := gtk.NewBox(gtk.OrientationVertical, 0)
	waiting := newDialogLabel("Fetching the file list from peers...", "dim-label")
	list.Append(waiting)

	scroll := gtk.NewScrolledWindow()
	scroll.AddCSSClass("view")
	scroll.SetVExpand(true)
	scroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	scroll.SetChild(list)

	content.Append(newDialogLabel("Select files", "section-title"))
	content.Append(newDialogLabel("Only the checked files and folders are downloaded.", "dim-label"))
	content.Append(toolbar)
	content.Append(scroll)
	content.Append(selection.summary)
	content.Append(dialogStatus.label)
	content.Append(newButtonRow(cancelButton, selection.apply))

	closed := false
	dialog.ConnectCloseRequest(func() bool {
		closed = true
		return false
	})

	var loadFiles func()
	loadFiles = func() {
		var (
			folderName string
			files      []downloadmanager.TorrentFile
		)

		runAsync(func() error {
			var err error
			folderName, files, err = h.GetTorrentFiles(torrentID)

			return err
		}, func(err error) {
			if closed {
				return
			}

			if err != nil {
				list.Remove(waiting)
				dialogStatus.failed("Could not load the file list", err)
				return
			}

			if len(files) == 0 {
				time.AfterFunc(time.Second, func() { onUI(loadFiles) })
				return
			}

			list.Remove(waiting)
			selection.build(list, folderName, files)
		})
	}

	loadFiles()

	selection.apply.ConnectClicked(func() {
		indexes := selection.selectedIndexes()

		selection.apply.SetSensitive(false)
		cancelButton.SetSensitive(false)
		dialogStatus.info("Applying selection...")

		runAsync(func() error { return h.SetTorrentFiles(torrentID, indexes, startAfterApply) }, func(err error) {
			cancelButton.SetSensitive(true)

			if err != nil {
				selection.updateSummary()
				dialogStatus.failed("Could not apply the selection", err)
				return
			}

			status.info(doneMessage)
			dialog.Close()
		})
	})

	dialog.Present()
}

func newTreeBranch(isLast bool) *gtk.Box {
	branch := gtk.NewBox(gtk.OrientationHorizontal, 0)
	branch.AddCSSClass("tree-branch")

	if isLast {
		branch.AddCSSClass("is-last")
	} else {
		branch.AddCSSClass("is-middle")
	}

	return branch
}
