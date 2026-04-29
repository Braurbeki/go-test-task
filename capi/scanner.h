#ifndef SCANNER_H
#define SCANNER_H

typedef int (*on_file_cb)(const char* root, const char* path, long size);
typedef void (*on_done_cb)(const char* root);

void scanner_set_callbacks(on_file_cb f, on_done_cb d);
void scanner_start(const char* root);
void scanner_stop(const char* root);
void scanner_resume(const char* root);

#endif
