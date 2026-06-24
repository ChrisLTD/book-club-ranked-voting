// Drag and Drop functionality for book ranking
(function() {
    'use strict';

    const bookList = document.getElementById('bookList');
    const rankingsInput = document.getElementById('rankings');
    const voteForm = document.getElementById('voteForm');

    if (!bookList || !rankingsInput || !voteForm) {
        return; // Not on the voting page
    }

    let draggedElement = null;
    let touchStartY = 0;
    let touchCurrentY = 0;
    let placeholder = null;

    // Initialize
    function init() {
        const bookItems = bookList.querySelectorAll('.book-item');
        bookItems.forEach(item => {
            // Desktop drag events
            item.addEventListener('dragstart', handleDragStart);
            item.addEventListener('dragend', handleDragEnd);
            item.addEventListener('dragover', handleDragOver);
            item.addEventListener('drop', handleDrop);
            item.addEventListener('dragenter', handleDragEnter);
            item.addEventListener('dragleave', handleDragLeave);

            // Touch events for mobile
            item.addEventListener('touchstart', handleTouchStart, { passive: false });
            item.addEventListener('touchmove', handleTouchMove, { passive: false });
            item.addEventListener('touchend', handleTouchEnd);
        });

        updateRankings();
    }

    // Desktop Drag Handlers
    function handleDragStart(e) {
        draggedElement = this;
        this.classList.add('dragging');
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/html', this.innerHTML);
    }

    function handleDragEnd(e) {
        this.classList.remove('dragging');
        
        // Remove drag-over class from all items
        const items = bookList.querySelectorAll('.book-item');
        items.forEach(item => item.classList.remove('drag-over'));
        
        draggedElement = null;
        updateRankings();
        updateRankBadges();
    }

    function handleDragOver(e) {
        if (e.preventDefault) {
            e.preventDefault();
        }
        e.dataTransfer.dropEffect = 'move';
        return false;
    }

    function handleDragEnter(e) {
        if (this !== draggedElement) {
            this.classList.add('drag-over');
        }
    }

    function handleDragLeave(e) {
        this.classList.remove('drag-over');
    }

    function handleDrop(e) {
        if (e.stopPropagation) {
            e.stopPropagation();
        }

        if (draggedElement !== this) {
            // Get all items
            const items = Array.from(bookList.querySelectorAll('.book-item'));
            const draggedIndex = items.indexOf(draggedElement);
            const targetIndex = items.indexOf(this);

            // Reorder
            if (draggedIndex < targetIndex) {
                bookList.insertBefore(draggedElement, this.nextSibling);
            } else {
                bookList.insertBefore(draggedElement, this);
            }

            // Add animation
            draggedElement.style.animation = 'slideIn 0.3s ease-out';
            setTimeout(() => {
                draggedElement.style.animation = '';
            }, 300);
        }

        this.classList.remove('drag-over');
        return false;
    }

    // Touch Handlers for Mobile
    function handleTouchStart(e) {
        draggedElement = this;
        touchStartY = e.touches[0].clientY;
        
        this.style.opacity = '0.7';
        this.style.transform = 'scale(1.05)';
        
        // Create placeholder
        placeholder = this.cloneNode(true);
        placeholder.style.opacity = '0.3';
        placeholder.style.pointerEvents = 'none';
    }

    function handleTouchMove(e) {
        e.preventDefault();
        
        if (!draggedElement) return;

        touchCurrentY = e.touches[0].clientY;
        const deltaY = touchCurrentY - touchStartY;

        // Move the element visually
        draggedElement.style.transform = `translateY(${deltaY}px) scale(1.05)`;

        // Find element under touch point
        const touchPoint = {
            x: e.touches[0].clientX,
            y: e.touches[0].clientY
        };

        draggedElement.style.pointerEvents = 'none';
        const elementBelow = document.elementFromPoint(touchPoint.x, touchPoint.y);
        draggedElement.style.pointerEvents = 'auto';

        if (elementBelow) {
            const droppableBelow = elementBelow.closest('.book-item');
            if (droppableBelow && droppableBelow !== draggedElement) {
                // Highlight potential drop target
                const items = bookList.querySelectorAll('.book-item');
                items.forEach(item => item.classList.remove('drag-over'));
                droppableBelow.classList.add('drag-over');
            }
        }
    }

    function handleTouchEnd(e) {
        if (!draggedElement) return;

        // Find the element at the touch point
        const touchPoint = {
            x: e.changedTouches[0].clientX,
            y: e.changedTouches[0].clientY
        };

        draggedElement.style.pointerEvents = 'none';
        const elementBelow = document.elementFromPoint(touchPoint.x, touchPoint.y);
        draggedElement.style.pointerEvents = 'auto';

        // Reset styles
        draggedElement.style.opacity = '';
        draggedElement.style.transform = '';

        // Remove highlights
        const items = bookList.querySelectorAll('.book-item');
        items.forEach(item => item.classList.remove('drag-over'));

        if (elementBelow) {
            const droppableBelow = elementBelow.closest('.book-item');
            if (droppableBelow && droppableBelow !== draggedElement) {
                // Reorder elements
                const items = Array.from(bookList.querySelectorAll('.book-item'));
                const draggedIndex = items.indexOf(draggedElement);
                const targetIndex = items.indexOf(droppableBelow);

                if (draggedIndex < targetIndex) {
                    bookList.insertBefore(draggedElement, droppableBelow.nextSibling);
                } else {
                    bookList.insertBefore(draggedElement, droppableBelow);
                }

                // Add animation
                draggedElement.style.animation = 'slideIn 0.3s ease-out';
                setTimeout(() => {
                    draggedElement.style.animation = '';
                }, 300);
            }
        }

        draggedElement = null;
        updateRankings();
        updateRankBadges();
    }

    // Update the hidden input with current rankings
    function updateRankings() {
        const items = bookList.querySelectorAll('.book-item');
        const rankings = Array.from(items).map(item => item.dataset.book);
        rankingsInput.value = JSON.stringify(rankings);
    }

    // Update rank badge numbers
    function updateRankBadges() {
        const items = bookList.querySelectorAll('.book-item');
        items.forEach((item, index) => {
            const badge = item.querySelector('.rank-badge');
            if (badge) {
                badge.textContent = index + 1;
            }
        });
    }

    // Form submission handler
    voteForm.addEventListener('submit', function(e) {
        const name = document.getElementById('name').value.trim();
        if (!name) {
            e.preventDefault();
            alert('Please enter your name');
            return false;
        }

        updateRankings();
        
        const rankings = rankingsInput.value;
        if (!rankings || rankings === '[]') {
            e.preventDefault();
            alert('Please rank at least one book');
            return false;
        }

        return true;
    });

    // Initialize on page load
    init();
})();
