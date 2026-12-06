<script>
(function(){
  var ids=["entrada","painel","colaboradores","perfil","feedback","promocao","organizacao","meu-espaco","estados"];
  function show(){
    var h=(location.hash||'').slice(1); if(ids.indexOf(h)<0) h='entrada';
    ids.forEach(function(id){var s=document.getElementById('tela-'+id); if(s) s.hidden=(id!==h);});
    document.querySelectorAll('.tab').forEach(function(t){ if(t.dataset.for===h) t.setAttribute('aria-current','page'); else t.removeAttribute('aria-current'); });
    window.scrollTo(0,0);
  }
  window.addEventListener('hashchange',show); show();
  document.querySelectorAll('#tela-entrada form').forEach(function(f){f.addEventListener('submit',function(e){e.preventDefault();});});

  // Colaboradores: filtro por nível + busca, com estado vazio
  var sc=document.getElementById('tela-colaboradores');
  if(sc){
    var btns=[].slice.call(sc.querySelectorAll('.seg button'));
    var rows=[].slice.call(sc.querySelectorAll('tbody tr'));
    var busca=sc.querySelector('#busca'), vazio=sc.querySelector('#sem-resultado'), tabela=sc.querySelector('table'), count=sc.querySelector('#contagem');
    var nivel='Todos';
    function norm(s){return s.toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g,'');}
    function apply(){
      var q=norm(busca.value.trim()), n=0;
      rows.forEach(function(r){
        var lv=r.querySelector('.lv').textContent.trim();
        var ok=(nivel==='Todos'||lv===nivel)&&(!q||norm(r.textContent).indexOf(q)>=0);
        r.hidden=!ok; if(ok)n++;
      });
      vazio.hidden=n>0; tabela.hidden=n===0;
      count.textContent=n===1?'Mostrando 1 pessoa nesta página':'Mostrando '+n+' pessoas nesta página';
    }
    btns.forEach(function(b){b.addEventListener('click',function(){
      nivel=b.textContent.trim();
      btns.forEach(function(o){o.setAttribute('aria-pressed',o===b?'true':'false');});
      apply();
    });});
    busca.addEventListener('input',apply);
    sc.querySelector('#limpar-filtros').addEventListener('click',function(){busca.value='';btns[0].click();busca.focus();});
  }

  // Registrar feedback: validação e confirmação
  var ff=document.getElementById('form-feedback');
  if(ff){
    ff.addEventListener('submit',function(e){
      e.preventDefault();
      var nota=ff.querySelector('input[name="nota"]:checked');
      var ent=ff.querySelector('#fb-entregas');
      var fn=ff.querySelector('#f-nota'), fe=ff.querySelector('#f-entregas');
      fn.classList.toggle('invalid',!nota);
      fe.classList.toggle('invalid',!ent.value.trim());
      ent.setAttribute('aria-invalid',ent.value.trim()?'false':'true');
      var bad=!nota||!ent.value.trim();
      ff.querySelector('#fb-bad').hidden=!bad;
      ff.querySelector('#fb-ok').hidden=bad;
      (bad?ff.querySelector('#fb-bad'):ff.querySelector('#fb-ok')).scrollIntoView({block:'center'});
    });
    ff.addEventListener('change',function(){ if(ff.querySelector('input[name="nota"]:checked')) ff.querySelector('#f-nota').classList.remove('invalid'); });
    ff.querySelector('#fb-entregas').addEventListener('input',function(e){ if(e.target.value.trim()) ff.querySelector('#f-entregas').classList.remove('invalid'); });
  }

  // Promoção: justificativa obrigatória
  var fp=document.getElementById('form-promo');
  if(fp){
    fp.addEventListener('submit',function(e){
      e.preventDefault();
      var j=fp.querySelector('#pr-just'), ok=!!j.value.trim();
      fp.querySelector('#f-just').classList.toggle('invalid',!ok);
      j.setAttribute('aria-invalid',ok?'false':'true');
      fp.querySelector('#pr-ok').hidden=!ok;
      if(ok) fp.querySelector('#pr-ok').scrollIntoView({block:'center'}); else j.focus();
    });
    fp.querySelector('#pr-just').addEventListener('input',function(e){ if(e.target.value.trim()) fp.querySelector('#f-just').classList.remove('invalid'); });
  }
})();
</script>
