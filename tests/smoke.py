"""Browser integration smoke test. Run against a test instance, not a personal library."""
import sys, os, json, time, zipfile, io
from pathlib import Path
from playwright.sync_api import sync_playwright
from PIL import Image
url, fixture, output = sys.argv[1:4]
output=Path(output); output.mkdir(parents=True,exist_ok=True)
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path=os.getenv('CHROMIUM','/usr/bin/chromium'),headless=True,args=['--no-sandbox'])
    page=browser.new_page(viewport={'width':1440,'height':1100},accept_downloads=True)
    errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
    page.goto(url);page.locator('#file').set_input_files(fixture)
    page.wait_for_function('document.querySelector("video").readyState >= 2',timeout=20000)
    page.locator('#second').fill('2');page.locator('#ms').fill('345');page.locator('#jump').click()
    page.wait_for_function('Math.abs(document.querySelector("video").currentTime-2.345)<0.002 && !document.querySelector("video").seeking')
    page.locator('[data-page="settings"]').click();page.locator('#output').fill(str(output));page.locator('#saveSettings').click();page.wait_for_function('document.querySelector("#toast").textContent.includes("actualizada")')
    page.locator('[data-page="player"]').click();page.locator('#captureFull').click();page.wait_for_function('document.querySelector("#toast").textContent.includes("PNG guardado")');time.sleep(.4)
    pngs=list(output.glob('*.png'));assert len(pngs)==1 and Image.open(pngs[0]).size==(320,240),pngs
    page.locator('#selectCrop').click();r=page.locator('#cropCanvas').bounding_box();x,y,w,h=[r[k] for k in ('x','y','width','height')];page.mouse.move(x+w*.43,y+h*.32);page.mouse.down();page.mouse.move(x+w*.58,y+h*.65,steps=8);page.mouse.up();page.locator('#captureCrop').click();page.wait_for_function('document.querySelector("#cropCanvas").hidden');pngs=list(output.glob('*.png'));assert len(pngs)==2;assert any(Image.open(i).width<320 for i in pngs)
    page.locator('#newBookmark').click();page.locator('#bmTitle').fill('Escena de prueba');page.locator('#bmNote').fill('Miniatura de prueba');page.locator('#bmColor').fill('#684491');page.locator('#bmSize').fill('22');page.locator('#saveBookmark').click();page.wait_for_function('document.querySelector("#badge").textContent==="1"')
    page.locator('[data-page="bookmarks"]').click();page.get_by_text('Escena de prueba',exact=True).wait_for();page.screenshot(path='/tmp/kaoru-bookmarks-preview.png',full_page=True)
    page.locator('#exportAll').click();page.wait_for_function('document.querySelector("#toast").textContent.includes("ZIP guardado")')
    with zipfile.ZipFile(next(output.glob('*.zip'))) as z:assert len(z.namelist())==2;assert json.loads(z.read('bookmarks.json'))['bookmarks'][0]['title']=='Escena de prueba'
    page.locator('#bookmarkGrid').get_by_role('button',name='▶ Ir').click();page.wait_for_function('!document.querySelector("#player").hidden');page.wait_for_function('!document.querySelector("video").seeking');page.screenshot(path='/tmp/kaoru-player-preview.png',full_page=True)
    page.locator('#speed').select_option('0.05');page.locator('#play').click();time.sleep(1);page.locator('#play').click();assert page.locator('#speedValue').inner_text()=='0.05×'
    page.reload();page.wait_for_function('document.querySelector("#badge").textContent==="1"');assert not errors,errors
    print('PASS: import, 2.345s seek, original PNG, cropped PNG, bookmark, ZIP, slow playback, persistence, no JS errors')
    browser.close()
