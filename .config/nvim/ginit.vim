" nvim-qt registers these commands after init.lua. Keep Qt's default if the font is unavailable.
if exists(':GuiFont') == 2
  silent! execute 'GuiFont Sarasa Term SC:h' . g:gui_font_size
endif
if exists(':GuiRenderLigatures') == 2
  GuiRenderLigatures 1
endif
