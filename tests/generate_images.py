import os
from pathlib import Path
from PIL import Image, ImageDraw
import pillow_heif
from pillow_heif import register_heif_opener
register_heif_opener()

def create_image(path: Path, format: str, color: tuple, size=(100, 100)):
    img = Image.new('RGB', size, color)
    draw = ImageDraw.Draw(img)
    draw.rectangle([20, 20, 80, 80], fill=(255, 255, 255))
    
    # Ensure directory exists
    path.parent.mkdir(parents=True, exist_ok=True)
    
    if format.lower() == 'heic':
        img.save(path, format="HEIF", quality=50)
    else:
        img.save(path)
    print(f"Created {path}")

def main():
    base_dir = Path("tests/data")
    if base_dir.exists():
        import shutil
        shutil.rmtree(base_dir)
    base_dir.mkdir(parents=True)

    # Basic images
    create_image(base_dir / "sample.jpg", "jpeg", (255, 0, 0))
    create_image(base_dir / "sample.png", "png", (0, 255, 0))
    
    try:
        create_image(base_dir / "sample.heic", "heic", (0, 0, 255))
    except Exception as e:
        print(f"Warning: Could not generate HEIC image: {e}")

    # Nested structure
    nested_dir = base_dir / "subdir" / "nested"
    create_image(nested_dir / "nested_sample.jpg", "jpeg", (128, 128, 0))
    create_image(nested_dir / "nested_sample.png", "png", (0, 128, 128))

if __name__ == "__main__":
    main()
