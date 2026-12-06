import io, sys
src = io.open(sys.argv[1], encoding='utf-8').read().split('\n')
out_path = sys.argv[2]
head = src[:41]            # linhas 1-41: cabeçalho + CSS base + CSS da Entrada
entrada = src[132:1417]    # linhas 133-1417: tela Entrada intacta
assert entrada[0].startswith('<section class="screen" id="tela-entrada"'), entrada[0]
assert entrada[-1].strip() == '</section>', entrada[-1]
css = io.open('parts/app.css', encoding='utf-8').read()
screens = io.open('parts/screens.html', encoding='utf-8').read()
js = io.open('parts/app.js', encoding='utf-8').read()
menu = [('painel','Painel'),('colaboradores','Colaboradores'),('organizacao','Organização'),('perfil','Perfil')]
def nav(active):
    links = ''.join('<a href="#%s"%s>%s</a>' % (k, ' aria-current="page"' if k == active else '', t) for k, t in menu)
    return ('<header class="top">\n  <a class="brand" href="#painel">Internal\'s Job Site</a>\n'
            '  <nav class="menu" aria-label="Principal">%s</nav>\n'
            '  <div class="me"><a class="btn sm" href="#feedback">Novo feedback</a>'
            '<span class="av sm" title="Marina Lopes · RH" aria-label="Marina Lopes, administradora">ML</span></div>\n</header>') % links
for k in ['painel','colaboradores','perfil','organizacao','']:
    screens = screens.replace('{{NAV:%s}}' % k, nav(k))
assert '{{NAV' not in screens
tabs = [('entrada','Entrada'),('painel','Painel'),('colaboradores','Colaboradores'),('perfil','Perfil'),
        ('feedback','Registrar feedback'),('promocao','Promoção'),('organizacao','Organização'),
        ('meu-espaco','Meu espaço'),('estados','Estados')]
switcher = ('<div class="switcher">\n  <span class="lbl2">Layout · Observatório v2</span>\n  <nav aria-label="Telas">'
            + ''.join('<a class="tab" href="#%s" data-for="%s">%s</a>' % (k, k, t) for k, t in tabs)
            + '</nav>\n</div>')
doc = '\n'.join(head) + '\n' + css + '</style>\n' + switcher + '\n' + '\n'.join(entrada) + '\n' + screens + js + '\n</body></html>\n'
io.open(out_path, 'w', encoding='utf-8', newline='\n').write(doc)
print(len(doc))
