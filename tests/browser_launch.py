from pathlib import Path
import os
import shutil


def launch_browser(playwright):
    override = os.environ.get('AIRLINK_CHROMIUM')
    chrome = Path(os.environ.get('ProgramFiles', 'C:/Program Files')) / 'Google/Chrome/Application/chrome.exe'
    executable = override or shutil.which('chromium') or (str(chrome) if chrome.is_file() else None)
    return playwright.chromium.launch(executable_path=executable, args=['--no-sandbox'])
