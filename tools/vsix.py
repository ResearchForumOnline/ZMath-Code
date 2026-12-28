"""Build a self-contained VS Code extension with Python's standard library."""
from pathlib import Path
import json,zipfile,xml.etree.ElementTree as ET
root=Path(__file__).resolve().parents[1]
here=root/'editors/vscode'
meta=json.loads((here/'package.json').read_text())
for f in ['syntax','snippets','language']:
    json.loads((here/(f+'.json')).read_text())
dest=root/'dist'/('zmath-code-'+meta['version']+'.vsix')
dest.parent.mkdir(parents=True,exist_ok=True)
manifest=f"""<?xml version="1.0" encoding="utf-8"?>
<PackageManifest Version="2.0.0" xmlns="http://schemas.microsoft.com/developer/vsx-schema/2011">
<Metadata>
<Identity Language="en-US" Id="{meta['name']}" Version="{meta['version']}" Publisher="{meta['publisher']}"/>
<DisplayName>{meta['displayName']}</DisplayName>
<Description xml:space="preserve">{meta['description']}</Description>
<Categories>Programming Languages,Snippets</Categories>
<Tags>zmath,zm,debugger</Tags>
<Properties>
<Property Id="Microsoft.VisualStudio.Code.Engine" Value="{meta['engines']['vscode']}"/>
<Property Id="Microsoft.VisualStudio.Code.ExtensionKind" Value="workspace"/>
<Property Id="Microsoft.VisualStudio.Code.ExecutesCode" Value="true"/>
</Properties>
<License>extension/LICENSE.txt</License>
</Metadata>
<Installation><InstallationTarget Id="Microsoft.VisualStudio.Code"/></Installation>
<Dependencies/>
<Assets>
<Asset Type="Microsoft.VisualStudio.Code.Manifest" Path="extension/package.json" Addressable="true"/>
<Asset Type="Microsoft.VisualStudio.Services.Content.Details" Path="extension/README.md" Addressable="true"/>
<Asset Type="Microsoft.VisualStudio.Services.Content.License" Path="extension/LICENSE.txt" Addressable="true"/>
</Assets>
</PackageManifest>"""
types="""<?xml version="1.0" encoding="utf-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="json" ContentType="application/json"/>
<Default Extension="vsixmanifest" ContentType="text/xml"/>
<Default Extension="js" ContentType="application/javascript"/>
<Default Extension="md" ContentType="text/markdown"/>
<Default Extension="txt" ContentType="text/plain"/>
</Types>"""
ET.fromstring(types)
ET.fromstring(manifest)
def add(z,name,data):
    info=zipfile.ZipInfo(name)
    info.create_system=3  # Match the Unix release builder even on Windows.
    z.writestr(info,data,compress_type=zipfile.ZIP_DEFLATED)
with zipfile.ZipFile(dest,'w') as z:
    add(z,'[Content_Types].xml',types)
    add(z,'extension.vsixmanifest',manifest)
    for f in ('package.json','README.md','language.json','syntax.json','snippets.json','extension.js'):
        add(z,'extension/'+f,(here/f).read_bytes())
    for f in ('LICENSE','NOTICE'):
        add(z,'extension/'+f+'.txt',(root/f).read_bytes())
with zipfile.ZipFile(dest) as z:
    assert z.testzip() is None
print(dest)
