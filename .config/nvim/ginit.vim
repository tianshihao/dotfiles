" nvim-qt registers these commands after init.lua. Keep Qt's default if the font is unavailable.
if exists(':GuiFont') == 2
  silent! GuiFont Sarasa Term SC:h20
endif
if exists(':GuiRenderLigatures') == 2
  GuiRenderLigatures 1
endif
