// Test-only oracle. Compare every real block, including partial edge blocks.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <jpeglib.h>

#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#include <wchar.h>
typedef wchar_t path_char;
#define ENTRY wmain
#define DASH L"-"
#define PATH_COMPARE wcscmp
#define OPEN_BINARY(path) _wfopen(path, L"rb")
#define TO_INT _wtoi
#else
typedef char path_char;
#define ENTRY main
#define DASH "-"
#define PATH_COMPARE strcmp
#define OPEN_BINARY(path) fopen(path, "rb")
#define TO_INT atoi
#endif

static jvirt_barray_ptr *read_blocks(struct jpeg_decompress_struct *img,
                                    const path_char *path) {
    FILE *file = PATH_COMPARE(path, DASH) == 0 ? stdin : OPEN_BINARY(path);
    if (!file) exit(2);
    jpeg_create_decompress(img);
    jpeg_stdio_src(img, file);
    jpeg_read_header(img, TRUE);
    jvirt_barray_ptr *blocks = jpeg_read_coefficients(img);
    fclose(file);
    return blocks;
}

int ENTRY(int argc, path_char **argv) {
    if (argc != 5) return 2;
#ifdef _WIN32
    if (_setmode(_fileno(stdin), _O_BINARY) == -1) return 2;
#endif
    struct jpeg_decompress_struct a, b;
    struct jpeg_error_mgr ae, be;
    a.err = jpeg_std_error(&ae);
    b.err = jpeg_std_error(&be);
    jvirt_barray_ptr *src = read_blocks(&a, argv[1]);
    jvirt_barray_ptr *dst = read_blocks(&b, argv[2]);
    if (a.num_components != b.num_components) return 3;
    for (int i = 0; i < a.num_components; i++) {
        jpeg_component_info *s = &a.comp_info[i], *d = &b.comp_info[i];
        if (s->component_id != d->component_id ||
            s->h_samp_factor != d->h_samp_factor ||
            s->v_samp_factor != d->v_samp_factor ||
            memcmp(s->quant_table->quantval, d->quant_table->quantval,
                   sizeof(s->quant_table->quantval))) return 4;
        JDIMENSION x = TO_INT(argv[3]) * s->h_samp_factor / (8 * a.max_h_samp_factor);
        JDIMENSION y = TO_INT(argv[4]) * s->v_samp_factor / (8 * a.max_v_samp_factor);
        if (x + d->width_in_blocks > s->width_in_blocks ||
            y + d->height_in_blocks > s->height_in_blocks) return 5;
        for (JDIMENSION j = 0; j < d->height_in_blocks; j++) {
            JBLOCKROW row = *a.mem->access_virt_barray((j_common_ptr)&a, src[i], y+j, 1, FALSE);
            JBLOCKROW out = *b.mem->access_virt_barray((j_common_ptr)&b, dst[i], j, 1, FALSE);
            if (memcmp(row+x, out, d->width_in_blocks * sizeof(JBLOCK))) return 6;
        }
    }
    jpeg_destroy_decompress(&a);
    jpeg_destroy_decompress(&b);
    return ae.num_warnings || be.num_warnings;
}
