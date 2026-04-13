find . -name "*.sh" -printf "%f
" | sed s/.sh$// | sort -r
