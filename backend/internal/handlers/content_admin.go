package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

func deleted(c *gin.Context, err error) {
	respond(c, gin.H{"deleted": true}, err)
}

// ---- categories

func (h *Handlers) AdminCategories(c *gin.Context) {
	list, err := h.Content.ListCategories(c.Request.Context(), c.DefaultQuery("kind", "template"), false)
	respond(c, list, err)
}

func (h *Handlers) AdminCreateCategory(c *gin.Context) {
	var in models.CategoryInput
	if !bindJSON(c, &in) {
		return
	}
	cat, err := h.Content.CreateCategory(c.Request.Context(), in)
	respond(c, cat, err)
}

func (h *Handlers) AdminUpdateCategory(c *gin.Context) {
	id, ok := idParam(c)
	var in models.CategoryInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	respond(c, gin.H{"updated": true}, h.Content.UpdateCategory(c.Request.Context(), id, in))
}

func (h *Handlers) AdminDeleteCategory(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteCategory(c.Request.Context(), id))
	}
}

// ---- backdrops

func (h *Handlers) AdminBackdrops(c *gin.Context) {
	list, err := h.Content.ListBackdrops(c.Request.Context(), repositories.ListFilter{Query: strings.TrimSpace(c.Query("q")), Category: c.Query("category")})
	respond(c, list, err)
}

func (h *Handlers) AdminCreateBackdrop(c *gin.Context) {
	in := models.BackdropInput{
		Title:       c.PostForm("title"),
		Description: c.PostForm("description"),
		CategoryID:  formUint(c, "categoryId"),
		IsActive:    formBool(c, "isActive"),
	}
	data, ok := h.readUpload(c)
	if !ok {
		return
	}
	b, err := h.Content.CreateBackdrop(c.Request.Context(), in, data)
	respond(c, b, err)
}

func (h *Handlers) AdminUpdateBackdrop(c *gin.Context) {
	id, ok := idParam(c)
	var in models.BackdropInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	b, err := h.Content.UpdateBackdrop(c.Request.Context(), id, in)
	respond(c, b, err)
}

func (h *Handlers) AdminDeleteBackdrop(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteBackdrop(c.Request.Context(), id))
	}
}

// ---- stickers

func (h *Handlers) AdminStickers(c *gin.Context) {
	list, err := h.Content.ListStickers(c.Request.Context(), repositories.ListFilter{Query: strings.TrimSpace(c.Query("q")), Category: c.Query("category")})
	respond(c, list, err)
}

func (h *Handlers) AdminCreateSticker(c *gin.Context) {
	in := models.StickerInput{
		Title:      c.PostForm("title"),
		Tags:       formTags(c),
		CategoryID: formUint(c, "categoryId"),
		IsActive:   formBool(c, "isActive"),
	}
	data, ok := h.readUpload(c)
	if !ok {
		return
	}
	s, err := h.Content.CreateSticker(c.Request.Context(), in, data)
	respond(c, s, err)
}

func (h *Handlers) AdminUpdateSticker(c *gin.Context) {
	id, ok := idParam(c)
	var in models.StickerInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	s, err := h.Content.UpdateSticker(c.Request.Context(), id, in)
	respond(c, s, err)
}

func (h *Handlers) AdminDeleteSticker(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteSticker(c.Request.Context(), id))
	}
}

// ---- fonts

func (h *Handlers) AdminFonts(c *gin.Context) {
	list, err := h.Content.ListFonts(c.Request.Context(), false)
	respond(c, list, err)
}

func (h *Handlers) AdminCreateFont(c *gin.Context) {
	in := models.FontInput{Family: c.PostForm("family"), Category: c.PostForm("category"), IsActive: formBool(c, "isActive")}
	data, ok := h.readUpload(c)
	if !ok {
		return
	}
	f, err := h.Content.CreateFont(c.Request.Context(), in, data)
	respond(c, f, err)
}

func (h *Handlers) AdminUpdateFont(c *gin.Context) {
	id, ok := idParam(c)
	var in models.FontInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	f, err := h.Content.UpdateFont(c.Request.Context(), id, in)
	respond(c, f, err)
}

func (h *Handlers) AdminDeleteFont(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteFont(c.Request.Context(), id))
	}
}

// ---- filters

func (h *Handlers) AdminFilters(c *gin.Context) {
	list, err := h.Content.ListFilters(c.Request.Context(), false)
	respond(c, list, err)
}

func (h *Handlers) AdminCreateFilter(c *gin.Context) {
	var in models.FilterInput
	if !bindJSON(c, &in) {
		return
	}
	f, err := h.Content.CreateFilter(c.Request.Context(), in)
	respond(c, f, err)
}

func (h *Handlers) AdminUpdateFilter(c *gin.Context) {
	id, ok := idParam(c)
	var in models.FilterInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	f, err := h.Content.UpdateFilter(c.Request.Context(), id, in)
	respond(c, f, err)
}

func (h *Handlers) AdminDeleteFilter(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteFilter(c.Request.Context(), id))
	}
}

// ---- frames

func (h *Handlers) AdminFrames(c *gin.Context) {
	list, err := h.Content.ListFrames(c.Request.Context(), false)
	respond(c, list, err)
}

func (h *Handlers) AdminCreateFrame(c *gin.Context) {
	var in models.FrameInput
	if !bindJSON(c, &in) {
		return
	}
	f, err := h.Content.CreateFrame(c.Request.Context(), in)
	respond(c, f, err)
}

func (h *Handlers) AdminUpdateFrame(c *gin.Context) {
	id, ok := idParam(c)
	var in models.FrameInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	f, err := h.Content.UpdateFrame(c.Request.Context(), id, in)
	respond(c, f, err)
}

func (h *Handlers) AdminDeleteFrame(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteFrame(c.Request.Context(), id))
	}
}

// ---- templates

func (h *Handlers) AdminTemplates(c *gin.Context) {
	list, err := h.Content.ListTemplates(c.Request.Context(), false, c.Query("category"))
	respond(c, list, err)
}

func (h *Handlers) AdminCreateTemplate(c *gin.Context) {
	var in models.TemplateInput
	if !bindJSON(c, &in) {
		return
	}
	t, err := h.Content.CreateTemplate(c.Request.Context(), in)
	respond(c, t, err)
}

func (h *Handlers) AdminUpdateTemplate(c *gin.Context) {
	id, ok := idParam(c)
	var in models.TemplateInput
	if !ok || !bindJSON(c, &in) {
		return
	}
	t, err := h.Content.UpdateTemplate(c.Request.Context(), id, in)
	respond(c, t, err)
}

func (h *Handlers) AdminDeleteTemplate(c *gin.Context) {
	if id, ok := idParam(c); ok {
		deleted(c, h.Content.DeleteTemplate(c.Request.Context(), id))
	}
}
